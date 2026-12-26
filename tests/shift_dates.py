"""Check shift dates, collisions and batch validation without writing to the database."""
from check import password
from playwright.sync_api import sync_playwright, expect
from uuid import uuid4

base = "http://127.0.0.1:8100"
engineer, shift = str(uuid4()), str(uuid4())
writes = []

def resources(route):
    response = route.fetch()
    data = response.json()
    branch = next(b["id"] for b in data["branches"] if b["name"] == "Центральное отделение")
    data["resources"]["engineers"] = [dict(id=engineer, name="Инженер QA", branch=branch)]
    data["resources"]["shifts"] = [dict(
        id=shift, branch_id=branch, courier_id=engineer, status="planned",
        start_at="2027-01-03T10:00:00+05:00", end_at="2027-01-03T19:00:00+05:00",
    )]
    route.fulfill(json=data)

def create(route):
    writes.append(route.request.post_data_json)
    route.fulfill(json=dict(id=str(uuid4())))

with sync_playwright() as pw:
    browser = pw.chromium.launch(channel="chrome", headless=True)
    page = browser.new_page(viewport=dict(width=390, height=920))
    page.set_default_timeout(12000)
    page.route("**/v1/resources", resources)
    page.route("**/v1/create", create)
    page.goto(base + "/dispatcher")
    page.locator("#username").fill("dispatcher")
    page.locator("#password").fill(password)
    page.locator("#kc-login").click()
    page.get_by_role("button", name="Смены", exact=True).click()
    page.get_by_label("Дата смены", exact=True).fill("2027-01-02")
    page.get_by_role("button", name="Добавить", exact=True).click()
    form = page.get_by_role("dialog")
    expect(form.get_by_label("Дата начала", exact=True)).to_have_value("2027-01-02")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    form.get_by_label("Дней подряд").fill("2")
    form.get_by_role("button", name="Сохранить").click()
    expect(form.get_by_role("alert")).to_contain_text("03.01.2027 10:00")
    assert not writes
    form.get_by_label("Дней подряд").fill("1")
    form.get_by_label("Дата начала", exact=True).fill("2027-01-04")
    expect(form.get_by_label("Дата окончания", exact=True)).to_have_value("2027-01-04")
    expect(form.get_by_text("Интервал", exact=False)).to_contain_text("04.01.2027")
    form.get_by_role("button", name="Сохранить").click()
    expect(form).not_to_be_visible()
    assert len(writes)==1 and writes[0]["start"]=="2027-01-04T09:00:00+05:00" and writes[0]["end"]=="2027-01-04T18:00:00+05:00"
    expect(page.get_by_label("Дата смены", exact=True)).to_have_value("2027-01-04")
    print("Shift dates, batch conflict and navigation OK")
    browser.close()
