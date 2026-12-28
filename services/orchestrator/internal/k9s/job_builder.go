package k9s

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	batchv1 "k8s.io/api/batch/v1"
	v1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/utils/ptr"
)

type JobBuilder struct {
	client *kubernetes.Clientset
}

func connectToK8s() (*kubernetes.Clientset, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		home, _ := os.UserHomeDir()
		configPath := filepath.Join(home, ".kube", "config")
		config, err = clientcmd.BuildConfigFromFlags("", configPath)
		if err != nil {
			return nil, err
		}
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}

	return clientset, nil
}

func New() (*JobBuilder, error) {
	clientset, err := connectToK8s()
	if err != nil {
		return nil, err
	}

	return &JobBuilder{
		client: clientset,
	}, nil
}

func (k JobBuilder) Clientset() *kubernetes.Clientset {
	return k.client
}

func (k JobBuilder) LaunchTranscodeJob(ctx context.Context, image, namespace, mediaUUID string, args []string) (*batchv1.Job, error) {
	jobName := fmt.Sprintf("transcoder-%s", mediaUUID)

	var backOffLimit int32 = 2
	labels := map[string]string{
		"app":        "transcoder",
		"media-uuid": mediaUUID,
	}

	jobSpec := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      jobName,
			Namespace: namespace,
			Labels:    labels,
		},
		Spec: batchv1.JobSpec{
			TTLSecondsAfterFinished: ptr.To(int32(300)),
			Template: v1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: labels,
				},
				Spec: v1.PodSpec{
					RestartPolicy: v1.RestartPolicyNever,
					SecurityContext: &v1.PodSecurityContext{
						RunAsNonRoot: ptr.To(true),
						RunAsUser:    ptr.To(int64(10001)),
						RunAsGroup:   ptr.To(int64(10001)),
						FSGroup:      ptr.To(int64(10001)),
						SeccompProfile: &v1.SeccompProfile{
							Type: v1.SeccompProfileTypeRuntimeDefault,
						},
					},
					Volumes: []v1.Volume{
						{
							Name: "work-out",
							VolumeSource: v1.VolumeSource{
								EmptyDir: &v1.EmptyDirVolumeSource{
									SizeLimit: resource.NewQuantity(10*1024*1024*1024, resource.BinarySI), // 10Gi max
								},
							},
						},
						{
							Name: "tmp-mc",
							VolumeSource: v1.VolumeSource{
								EmptyDir: &v1.EmptyDirVolumeSource{
									SizeLimit: resource.NewQuantity(10*1024*1024, resource.BinarySI), // 10MBi max
								},
							},
						},
					},
					InitContainers: []v1.Container{
						{
							Name:  jobName,
							Image: image,
							SecurityContext: &v1.SecurityContext{
								AllowPrivilegeEscalation: ptr.To(false),
								ReadOnlyRootFilesystem:   ptr.To(true),
								Capabilities: &v1.Capabilities{
									Drop: []v1.Capability{"ALL"},
								},
							},
							VolumeMounts: []v1.VolumeMount{
								{
									Name:      "work-out",
									MountPath: "/out",
								},
							},
							Args: args,
							Resources: v1.ResourceRequirements{
								Limits: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("3"),
									v1.ResourceMemory: resource.MustParse("3Gi"),
								},
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("2"),
									v1.ResourceMemory: resource.MustParse("1Gi"),
								},
							},
						},
					},
					Containers: []v1.Container{
						{
							Name:    jobName + "-uploader",
							Image:   "pgsty/mc:RELEASE.2026-08-04T00-00-00Z",
							Command: []string{"/bin/sh", "-c"},
							Args:    uploaderScriptArgs(),
							Env: []v1.EnvVar{
								{
									Name:  "MEDIA_UUID",
									Value: mediaUUID,
								},
								{
									Name: "MC_HOST_minio_target",
									ValueFrom: &v1.EnvVarSource{
										SecretKeyRef: &v1.SecretKeySelector{
											LocalObjectReference: v1.LocalObjectReference{
												Name: "catalog-secrets",
											},
											Key: "mc-host-url",
										},
									},
								},
								{
									Name:  "HOME",
									Value: "/tmp",
								},
							},
							VolumeMounts: []v1.VolumeMount{
								{
									Name:      "work-out",
									MountPath: "/out",
									ReadOnly:  true,
								},
								{
									Name:      "tmp-mc",
									MountPath: "/tmp",
								},
							},
							SecurityContext: &v1.SecurityContext{
								AllowPrivilegeEscalation: ptr.To(false),
								ReadOnlyRootFilesystem:   ptr.To(true),
								Capabilities: &v1.Capabilities{
									Drop: []v1.Capability{"ALL"},
								},
							},
							Resources: v1.ResourceRequirements{
								Limits: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("500m"),
									v1.ResourceMemory: resource.MustParse("256Mi"),
								},
								Requests: v1.ResourceList{
									v1.ResourceCPU:    resource.MustParse("100m"),
									v1.ResourceMemory: resource.MustParse("128Mi"),
								},
							},
						},
					},
				},
			},
			BackoffLimit: &backOffLimit,
		},
	}

	return k.client.BatchV1().Jobs(namespace).Create(ctx, jobSpec, metav1.CreateOptions{})
}

func uploaderScriptArgs() []string {
	script := `set -e
TODAY=$(date -u +%Y%m%d)
mc mirror --exclude "metadata.json" --exclude "segments_telemetry.ndjson" /out/ minio_target/media/processed/${MEDIA_UUID}/
mc cp /out/metadata.json minio_target/media/processed/${MEDIA_UUID}/metadata.json

if [ -f /out/segments_telemetry.ndjson ]; then
	mc cp /out/segments_telemetry.ndjson minio_target/datalake-vaqike/st_raw_segments/date=${TODAY}/${MEDIA_UUID}.ndjson
fi
`
	return []string{script}
}
