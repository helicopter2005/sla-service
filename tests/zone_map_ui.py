"""Compare the map address lookup with the booking API on the city profile."""
from check import password
from playwright.sync_api import sync_playwright, expect
from uuid import uuid4

base = "http://127.0.0.1:8100"
addresses = [
    ("Республики 12", "улица Республики, 12", "Центральное отделение"),
    ("Широтная 100", "Широтная улица, 100", "Восточное отделение"),
    ("Газовиков 20", "улица Газовиков, 20", "Заречное отделение"),
]
with sync_playwright() as pw:
    browser = pw.chromium.launch(channel="chrome", headless=True, args=["--enable-unsafe-swiftshader"])
    page = browser.new_page(viewport=dict(width=1280, height=960))
    page.set_default_timeout(12000)
    errors=[]
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.goto(base + "/admin")
    page.locator("#username").fill("admin")
    page.locator("#password").fill(password)
    page.locator("#kc-login").click()
    with page.expect_response("**/v1/service-zones") as zones:
        page.get_by_text("Карта зон обслуживания", exact=True).click()
    sites = zones.value.json()["sites"]
    assert len(sites) == 3
    page.locator(".zoneCanvas canvas").wait_for()
    catalog = page.request.post(base + "/v1/catalog").json()
    service = next((s["id"] for s in catalog["services"]), str(uuid4()))
    for query, address, name in addresses:
        page.get_by_role("combobox", name="Проверить адрес в зоне").fill(query)
        with page.expect_response("**/v1/service-zones") as result:
            page.get_by_role("option", name=address, exact=True).click()
        match = result.value.json()["match"]
        assert match["branch"] == next(z["id"] for z in sites if z["name"] == name)
        windows = page.request.post(base + "/v1/windows", data=dict(service=service, days=1, address=address))
        assert windows.ok and windows.json()["branch"] == match["branch"]
        expect(page.locator(".zoneActions [role=status]")).to_contain_text(name)
        page.locator(".zoneCanvas .maplibregl-marker").wait_for()
    assert len(set(page.locator(".zoneLegend i").evaluate_all("els=>els.map(e=>getComputedStyle(e).backgroundColor)"))) == 3
    page.set_viewport_size(dict(width=390, height=920))
    page.get_by_role("button", name="Показать весь город").click()
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    assert not errors, errors
    expect(page.get_by_text("Не удалось отобразить карту.", exact=False)).to_have_count(0)
    print("Three colours, address markers and booking zone agreement OK")
    browser.close()
