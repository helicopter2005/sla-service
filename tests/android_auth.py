"""PKCE smoke with real Keycloak. Never log the redirect or tokens."""
from check import password
from playwright.sync_api import sync_playwright
from urllib.parse import urlencode, urlparse, parse_qs
from urllib.request import urlopen, Request
import secrets, hashlib, base64, json

issuer = "http://127.0.0.1:8105/realms/sla/protocol/openid-connect/"
client = dict(client_id="sla-android",redirect_uri="ru.sla.engineer:/callback")
verifier = secrets.token_urlsafe(48)
challenge = base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).decode().rstrip("=")
state = secrets.token_urlsafe()
params = dict(**client,scope="openid",response_type="code",state=state,
              code_challenge_method="S256",code_challenge=challenge)
with sync_playwright() as pw:
    browser = pw.chromium.launch(channel="chrome",headless=True)
    p = browser.new_page()
    p.goto(issuer+"auth?"+urlencode(params))
    p.fill("#username","engineer")
    p.fill("#password",password)
    with p.expect_response(lambda r:r.status==302 and r.headers.get("location","").startswith(client["redirect_uri"]+"?"),timeout=12000) as captured:
        p.locator("#kc-login").click(no_wait_after=True)
    result = parse_qs(urlparse(captured.value.headers["location"]).query)
    browser.close()
assert result["state"]==[state]
payload = dict(**client,code=result["code"][0],code_verifier=verifier,grant_type="authorization_code")
token = json.load(urlopen(issuer+"token",urlencode(payload).encode(),timeout=8))["access_token"]
req = Request("http://127.0.0.1:8100/v1/plan",b"{}",headers={"Authorization":"Bearer "+token,"Content-Type":"application/json"})
assert isinstance(json.load(urlopen(req,timeout=8))["shifts"],list)
print("Android client PKCE + engineer plan OK")
