import os
import boto3
import requests

def main() -> None:
    ak = open('/creds/access_key', encoding="utf-8").read().strip()
    sk = open('/creds/secret_key', encoding="utf-8").read().strip()
    
    s3 = boto3.client('s3',
         endpoint_url='http://minio.minio.svc.cluster.local:9000',
         aws_access_key_id=ak,
         aws_secret_access_key=sk)

    host = os.environ['HOST']
    token = os.environ['TOKEN']
    
    obj = s3.get_object(Bucket='datalake-vaqike', Key='st_raw_segments/date=20261228/01a2be80-2768-7e9d-a5f3-06e7fe0ccebf.ndjson')
    data = obj['Body'].read()
    
    url = f"{host}/api/2.0/fs/files/Volumes/vaqike/bronze/st_segments_media/date=20261228/01a2be80-2768-7e9d-a5f3-06e7fe0ccebf.ndjson"
    res = requests.put(
        url,
        headers={"Authorization": f"Bearer {token}"},
        data=data,
        timeout=60,
    )
    res.raise_for_status()
    print('Upload OK: ', res.status_code)

if __name__ == "__main__":
    main()
