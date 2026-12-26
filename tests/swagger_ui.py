"""Exercise the Swagger browser on the local city profile with read-only requests."""
from check import password
from playwright.sync_api import sync_playwright, expect


def execute(page, path, status):
    operation = page.locator(".opblock").filter(
        has=page.locator(".opblock-summary-path").get_by_text(path, exact=True),
    )
    operation.locator(".opblock-summary-control").click()
    operation.get_by_role("button", name="Try it out", exact=True).click()
    with page.expect_response(lambda response: response.url.endswith(path) and response.request.method == "POST") as result:
        operation.get_by_role("button", name="Execute", exact=True).click()
    assert result.value.status == status
    return result.value.json()


with sync_playwright() as pw:
    browser = pw.chromium.launch(channel="chrome", headless=True)
    page = browser.new_page()
    page.set_default_timeout(12000)
    page.goto("http://127.0.0.1:8100/swagger/")
    assert execute(page, "/v1/catalog", 200)["branches"]
    execute(page, "/v1/matrix", 200)
    page.get_by_role("button", name="Войти через Keycloak").click()
    page.locator("#username").fill("dispatcher")
    page.locator("#password").fill(password)
    page.locator("#kc-login").click()
    expect(page.get_by_text("Роль · dispatcher", exact=True)).to_be_visible(timeout=12000)
    expect(page).to_have_url("http://127.0.0.1:8100/swagger/")
    assert execute(page, "/v1/resources", 200)["branches"]
    assert execute(page, "/v1/activity", 403)["error"]
    engineer = browser.new_page()
    engineer.set_default_timeout(12000)
    engineer.goto("http://127.0.0.1:8100/swagger/")
    engineer.get_by_role("button", name="Войти через Keycloak").click()
    engineer.locator("#username").fill("engineer")
    engineer.locator("#password").fill(password)
    engineer.locator("#kc-login").click()
    expect(engineer.get_by_text("Роль · engineer", exact=True)).to_be_visible(timeout=12000)
    assert isinstance(execute(engineer, "/v1/plan", 200)["shifts"], list)
    execute(engineer, "/v1/schedule", 403)
    print("Swagger UI public requests, Keycloak login, engineer plan and role restrictions OK")
    browser.close()
