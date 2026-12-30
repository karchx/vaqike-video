import os
import boto3
import requests
import json
from datetime import datetime
from zoneinfo import ZoneInfo

patch_url = (
    "https://kubernetes.default.svc"
    "/api/v1/namespaces/vaqikede/configmaps/watermark-state"
)

with open("/var/run/secrets/kubernetes.io/serviceaccount/token", 'r') as t:
    sa_token = t.read().strip()

def clean_ndjson(raw_bytes: bytes) -> bytes:
    lines = []
    for raw_line in raw_bytes.decode('utf-8').splitlines():
        line = raw_line.strip()
        if not line:
            continue
        
        if line.startswith('"') and line.endswith('"'):
            decoded = json.loads(line)
            if isinstance(decoded, str):
                line = decoded.strip()

        lines.append(line)

    return ("\n".join(lines) + "\n").encode("utf-8")

def load_state() -> dict:
    with open('/watermark/state.json', 'r') as f:
        try:
            data = json.load(f)
        except json.JSONDecodeError:
            data = {}
    return data

def save_state(new_state: dict):
    payload = {
        "data": new_state 
    }

    res_patch = requests.patch(
        patch_url,
        headers={
            "Authorization": f"Bearer {sa_token}",
            "Content-Type": "application/merge-patch+json",
            "Accept": "application/json",
        },
        json=payload,
        verify="/var/run/secrets/kubernetes.io/serviceaccount/ca.crt",
        timeout=15
    )

    res_patch.raise_for_status()


def main() -> None:
    gt_tz = ZoneInfo("America/Guatemala")
    today = datetime.now(gt_tz).strftime("%Y%m%d")
    ak = open('/creds/access_key', encoding="utf-8").read().strip()
    sk = open('/creds/secret_key', encoding="utf-8").read().strip()
    state = load_state()
    active_day = max([today, *state.values()]) if state else today
    
    s3 = boto3.client('s3',
         endpoint_url='http://minio.minio.svc.cluster.local:9000',
         aws_access_key_id=ak,
         aws_secret_access_key=sk)

    paginator = s3.get_paginator("list_objects_v2")

    host = os.environ['HOST']
    token = os.environ['TOKEN']
    bucket = 'datalake-vaqike'
    files = set()

    pages = paginator.paginate(
        Bucket=bucket,
        Prefix=f"st_raw_segments/date={today}",
    )

    for page in pages:
        for obj in page.get("Contents", []):
            key = obj['Key']
            if key.endswith('.ndjson'):
                files.add(key)

   
    for file in files:
        filename = os.path.basename(file)
        uuid = filename.removesuffix('.ndjson')
        watermark_date = state.get(uuid, None)

        if watermark_date is not None and watermark_date == today:
            continue

        obj = s3.get_object(Bucket=bucket, Key=file)
        raw_data = obj['Body'].read()

        clean_data = clean_ndjson(raw_data)
        
        url = f"{host}/api/2.0/fs/files/Volumes/vaqike/raw/st_segments_media/date={today}/{filename}"
        res = requests.put(
            url,
            headers={"Authorization": f"Bearer {token}"},
            data=clean_data,
            timeout=60,
        )
        res.raise_for_status()

        if watermark_date is None or today >= watermark_date:
            prev_keys = set(state.keys())
            state[uuid] = today
            state = {k:v for k,v in state.items() if v == active_day}
            deleted = {k:None for k in (prev_keys - set(state.keys()))}

            save_state(state|deleted)
            
        print('Upload OK: ', res.status_code)


if __name__ == "__main__":
    main()

