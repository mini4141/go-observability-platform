"""List monitored services from the API. Usage: API_URL=http://localhost:8080 python svc_list.py"""
import json
import os
import urllib.request

api = os.environ.get("API_URL", "http://localhost:8080")
with urllib.request.urlopen(f"{api}/v1/services", timeout=10) as r:
    services = json.load(r)
print(f"{'ID':<4}{'NAME':<14}{'ENV':<8}LAST SEEN")
for s in services:
    print(f"{s['id']:<4}{s['name']:<14}{s['env']:<8}{s['last_seen']}")
