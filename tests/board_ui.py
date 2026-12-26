"""Follow tests/roles_ui.py on the same isolated database."""
from check import password, sql, prefix
from playwright.sync_api import sync_playwright
import os

assert os.getenv("COMPOSE_PROJECT_NAME","").startswith("sla_roles_ui") and prefix=="89"
day,order,code=sql("dispatch_db","select (time_window_start at time zone 'Asia/Yekaterinburg')::date,id,access_code from orders where status='confirmed' limit 1").split("|")
base="http://127.0.0.1:8900/"
with sync_playwright() as pw:
    browser=pw.chromium.launch(channel="chrome",headless=True,args=["--enable-unsafe-swiftshader"])
    p=browser.new_page()
    p.set_default_timeout(12000)
    p.goto(base+"dispatcher")
    p.get_by_label("Пароль").fill(password)
    p.get_by_role("button",name="Войти",exact=True).click()
    p.get_by_label("Дата смены").fill(day)
    p.get_by_text("Карточка",exact=True).first.wait_for()
    p.locator(".board summary").click()
    with p.expect_response("**/v1/route") as result:
        p.locator(".board button[title]").first.click()
    assert result.value.ok
    p.locator(".board .maplibregl-marker").first.wait_for()
    p.get_by_text("Карточка",exact=True).first.click()
    p.get_by_text("Сохранить контакты и детали").wait_for()
    p.goto(base+"visit#"+order+"/"+code)
    p.get_by_text("Обновить статус",exact=True).wait_for()
    p.get_by_text("Отменить визит",exact=True).wait_for()
    assert not p.get_by_text("Сохранить контакты и детали").count()
    print("Route, map, dispatcher and private cards OK")
    browser.close()
