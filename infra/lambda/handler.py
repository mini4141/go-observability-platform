"""Scheduled automation: writes a heartbeat object to S3 and logs it to CloudWatch."""
import json
import os
import time

import boto3


def handler(event, context):
    key = f"automation/heartbeat-{int(time.time())}.json"
    body = {"function": context.function_name, "event": event, "ts": time.time()}
    boto3.client("s3").put_object(Bucket=os.environ["BUCKET"], Key=key, Body=json.dumps(body))
    print(json.dumps({"msg": "heartbeat written", "key": key}))
    return {"key": key}
