package k9s

import (
	"context"
	"fmt"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/cache"
)

type TrancodeResult struct {
	DurationMs         int64  `json:"duration_ms"`
	ManifestObjectKey  string `json:"manifest_object_key"`
	ThumbnailObjectKey string `json:"thumbnail_object_key"`
}

type OnJobFinished func(ctx context.Context, mediaUUID string, succeeded bool, errMsg string)

func WatchTranscoderJobs(ctx context.Context, clientset *kubernetes.Clientset, namespace string, handler OnJobFinished) error {
	factory := informers.NewSharedInformerFactoryWithOptions(
		clientset,
		30*time.Second, // resync period
		informers.WithNamespace(namespace),
		informers.WithTweakListOptions(func(opts *metav1.ListOptions) {
			opts.LabelSelector = "app=transcoder"
		}),
	)

	jobInformer := factory.Batch().V1().Jobs().Informer()

	_, err := jobInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		UpdateFunc: func(oldJob, newObj any) {
			job, ok := newObj.(*batchv1.Job)
			if !ok {
				return
			}
			evaluateJobStatus(ctx, job, handler)
		},
	})

	if err != nil {
		return fmt.Errorf("failed to register event handler: %w", err)
	}
	factory.Start(ctx.Done())
	if !cache.WaitForCacheSync(ctx.Done(), jobInformer.HasSynced) {
		return fmt.Errorf("timed out waiting for job informer cache sync")
	}
	<-ctx.Done()
	return nil
}

func evaluateJobStatus(ctx context.Context, job *batchv1.Job, handler OnJobFinished) {
	mediaUUID, exists := job.Labels["media-uuid"]
	if !exists || mediaUUID == "" {
		return
	}

	for _, cond := range job.Status.Conditions {
		if cond.Status != v1.ConditionTrue {
			continue
		}

		switch cond.Type {
		case batchv1.JobComplete:
			handler(ctx, mediaUUID, true, "")
			return
		case batchv1.JobFailed:
			handler(ctx, mediaUUID, false, "")
			return
		}
	}
}
