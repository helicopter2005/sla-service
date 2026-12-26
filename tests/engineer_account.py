"""Provision engineers only in a dedicated city stack on port 8900."""
import os
from datetime import datetime, timedelta, timezone
from secrets import token_hex, token_urlsafe
from uuid import uuid4

from check import password
from playwright.sync_api import sync_playwright, expect

assert os.getenv("COMPOSE_PROJECT_NAME", "").startswith("sla_account_")
base = "http://127.0.0.1:8900"
suffix = token_hex(6)
username = "engineer-" + suffix
email = username + "@example.invalid"
temporary = "Qa1!" + token_urlsafe(18)
new_password = "Qa2!" + token_urlsafe(18)

with sync_playwright() as pw:
    browser = pw.chromium.launch(channel="chrome", headless=True)
    admin = browser.new_page()
    admin.set_default_timeout(12000)
    admin.goto(base + "/admin")
    admin.locator("#username").fill("admin")
    admin.locator("#password").fill(password)
    with admin.expect_response("**/protocol/openid-connect/token") as token_reply:
        admin.locator("#kc-login").click()
    auth = {"Authorization": "Bearer " + token_reply.value.json()["access_token"]}
    api = admin.request
    admin.get_by_role("button", name="Инженеры", exact=True).click()
    admin.get_by_role("button", name="Добавить", exact=True).click()
    office = admin.get_by_label("Отделение инженера", exact=True)
    office.select_option(label="Восточное отделение")
    branch = office.input_value()
    admin.get_by_label("Название или имя", exact=True).fill("Тестов Иван " + suffix)
    admin.get_by_label("Логин Keycloak").fill(username)
    admin.get_by_label("Email", exact=True).fill(email)
    admin.get_by_label("Временный пароль").fill(temporary)
    with admin.expect_response("**/v1/create") as creation:
        admin.get_by_role("button", name="Сохранить", exact=True).click()
    assert creation.value.status == 200, creation.value.status
    engineer = creation.value.json()["id"]
    resources = api.post(base+"/v1/resources", headers=auth, data={}).json()
    expect(admin.get_by_label("Отделение", exact=True)).to_have_value(branch)
    record = next(e for e in resources["resources"]["engineers"] if e["id"] == engineer)
    assert record["branch"] == branch
    accounts = api.post(base+"/v1/employees", headers=auth, data={}).json()
    assert next(a["ID"] for a in accounts if a["Username"] == username) == record["employee"]

    body = dict(kind="engineer", branch=branch, name="Тестов Повтор",
                account=dict(username=username, email=email, password=temporary))
    assert api.post(base+"/v1/create",headers=auth,data=body).status == 409
    body["branch"] = str(uuid4())
    body["account"]["username"] += "-rollback"
    body["account"]["email"] = body["account"]["username"]+"@example.invalid"
    assert api.post(base+"/v1/create",headers=auth,data=body).status == 400
    accounts = api.post(base+"/v1/employees", headers=auth, data={}).json()
    assert not any(a["Username"]==body["account"]["username"] for a in accounts)

    west = next(b["id"] for b in resources["branches"] if b["name"] == "Центральное отделение")
    edit_body = dict(kind="engineer", id=engineer, changes=dict(branch=west))
    assert api.post(base+"/v1/edit",headers=auth,data=edit_body).status == 200
    updated = api.post(base+"/v1/resources",headers=auth,data={}).json()
    assert next(e for e in updated["resources"]["engineers"] if e["id"] == engineer)["branch"] == west
    dispatcher = browser.new_page()
    dispatcher.goto(base + "/dispatcher")
    dispatcher.locator("#username").fill("dispatcher")
    dispatcher.locator("#password").fill(password)
    with dispatcher.expect_response("**/protocol/openid-connect/token") as reply:
        dispatcher.locator("#kc-login").click()
    permissions = {"Authorization":"Bearer "+reply.value.json()["access_token"]}
    start = datetime.now(timezone.utc)+timedelta(days=2)
    shift = dict(kind="shift", branch=branch, engineer=engineer, start=start.isoformat(), end=(start+timedelta(hours=2)).isoformat())
    assert api.post(base+"/v1/create",headers=permissions,data=shift).status == 400
    shift["branch"]=west
    assert api.post(base+"/v1/create",headers=permissions,data=shift).status == 200
    edit_body["changes"]["branch"]=branch
    assert api.post(base+"/v1/edit",headers=auth,data=edit_body).status == 409

    engineer_page = browser.new_page()
    engineer_page.set_default_timeout(12000)
    engineer_page.goto(base+"/swagger/")
    engineer_page.get_by_role("button",name="Войти через Keycloak").click()
    engineer_page.locator("#username").fill(username)
    engineer_page.locator("#password").fill(temporary)
    engineer_page.locator("#kc-login").click()
    engineer_page.locator("#password-new").fill(new_password)
    engineer_page.locator("#password-confirm").fill(new_password)
    engineer_page.locator("input[type=submit],button[type=submit]").first.click()
    expect(engineer_page.get_by_text("Роль · engineer", exact=True)).to_be_visible(timeout=12000)
    browser.close()
    print("Engineer creation, department selection and transfer rules, account rollback and first login OK")
