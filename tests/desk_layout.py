"""Browser regression on the city profile. Only schedule reads are stubbed."""
from check import password
from playwright.sync_api import sync_playwright
from datetime import datetime, timedelta, timezone
from uuid import uuid4

now = datetime.now(timezone(timedelta(hours=5))).replace(second=0,microsecond=0)
def at(offset):
    return (now+timedelta(minutes=offset)).isoformat()

def job(start):
    return dict(ID=str(uuid4()),Service="Установка оборудования",Address="Солнечный проезд, 26",Start=at(start),End=at(start+30),Travel=600,Status="confirmed",Latitude=57.16,Longitude=65.53)

routes=[dict(ID=str(uuid4()),Name="Инженер 01",State="planned",Ready=at(-120),End=at(480),Version=1,Jobs=[dict(job(-120),Status="completed",Arrived=at(-80)),job(-60),job(-10),job(90),job(120)],Depot=dict(Latitude=57.1522,Longitude=65.5272),ReturnSeconds=900)]
with sync_playwright() as pw:
    browser=pw.chromium.launch(channel="chrome",headless=True,args=["--enable-unsafe-swiftshader"])
    page=browser.new_page(viewport=dict(width=1280,height=960))
    page.set_default_timeout(10000)
    page.route("**/v1/schedule",lambda r:r.fulfill(json=dict(routes=routes)))
    page.goto("http://127.0.0.1:8100/dispatcher")
    page.fill("#username","dispatcher")
    page.fill("#password",password)
    page.click("#kc-login")
    page.locator(".board summary").click()
    assert page.get_by_text("Окно истекло · прибытие не отмечено", exact=True).count()==1
    assert page.get_by_text("Прибыл с опозданием", exact=True).count()==1
    assert page.locator(".visit.overdue").count()==2
    assert page.locator(".visit.risk").count()==1
    for w in [1280,390,768]:
        page.set_viewport_size(dict(width=w,height=960))
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), w
        assert page.locator(".visit").evaluate_all("""els=>els.length===5&&els.every(e=>getComputedStyle(e).color==="rgb(255, 255, 255)"&&e.scrollWidth<=e.clientWidth)""")
        assert page.locator(".autoRefresh input").bounding_box()["width"]<25
    page.set_viewport_size(dict(width=1280,height=960))
    page.locator(".mapPick").click()
    page.locator(".routePreview .maplibregl-marker").first.wait_for()
    page.locator(".visit").last.click()
    page.get_by_text("Открыть заявку",exact=True).wait_for()
    page.get_by_role("button",name="Назначения",exact=True).click()
    page.locator(".assignment").first.wait_for()
    for w in [1280,390,768]:
        page.set_viewport_size(dict(width=w,height=960))
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), w
        assert page.locator(".assignControls").count()==2
        assert page.locator(".lockedReason").count()==3
    print("Dispatcher layout OK")
    browser.close()
