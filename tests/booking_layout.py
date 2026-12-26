"""Check both panels without creating records on the city setup."""
from check import password
from playwright.sync_api import sync_playwright, expect
from uuid import uuid4

base="http://127.0.0.1:8100"
def button(name):
    return p.get_by_role("button",name=name,exact=True)
def widths():
    for width in (1280,768,390):
        p.set_viewport_size(dict(width=width,height=920))
        assert p.evaluate("document.documentElement.scrollWidth <= innerWidth"),width

with sync_playwright() as pw:
    browser=pw.chromium.launch(channel="chrome",headless=True)
    p=browser.new_page()
    p.set_default_timeout(10000)
    p.goto(base+"/admin")
    p.fill("#username","admin")
    p.fill("#password",password)
    p.click("#kc-login")
    p.locator(".resource").first.wait_for()
    widths()
    search=p.get_by_role("searchbox")
    search.fill("несуществующийфильтр")
    button("Сбросить поиск").click()
    button("Услуги").click()
    button("Добавить").click()
    p.get_by_label("Монтаж оборудования").check()
    p.get_by_role("checkbox",name="Роутер").check()
    p.get_by_label("Количество Роутер").fill("3")
    widths()
    button("Назад").click()
    print("Admin OK")
    catalog=dict(branches=[dict(id="1",name="Центральное отделение")],services=[dict(name="Подключение домашнего интернета",minutes=60,id="2"),dict(name="Диагностика сети",minutes=30,id="3")],policy=dict(horizon=5))
    p.route("**/v1/catalog",lambda r:r.fulfill(json=catalog))
    slots=["2027-01-11T09:30:00+05:00","2027-01-11T10:00:00+05:00"]
    p.route("**/v1/windows",lambda r:r.fulfill(json=dict(branch="1",windows=slots)))
    order,code=str(uuid4()),str(uuid4())
    p.route("**/v1/book",lambda r:r.fulfill(json=dict(order=order,code=code,status="confirmed",window=slots[0])))
    p.add_init_script("Object.defineProperty(navigator,'clipboard',{value:{writeText:async t=>window.testCopy=t,readText:async()=>window.testCopy}})")
    p.goto(base)
    p.get_by_role("combobox").fill("Республики 12")
    p.get_by_role("option",name="улица Республики, 12",exact=True).click()
    widths()
    button("Найти время").click()
    p.locator(".times button").first.click()
    widths()
    button("Продолжить").click()
    p.get_by_label("Имя",exact=True).fill("Иван")
    p.get_by_label("Телефон",exact=True).fill("+79991234567")
    p.locator(".extra summary").click()
    p.get_by_label("Квартира").fill("45")
    widths()
    assert p.get_by_label("Подъезд",exact=True).bounding_box()["y"]==p.get_by_label("Этаж",exact=True).bounding_box()["y"]
    button("Дата и время").click()
    button("Продолжить").click()
    expect(p.get_by_label("Имя",exact=True)).to_have_value("Иван")
    button("Подтвердить запись").click()
    button("Скопировать личную ссылку").click()
    expect(p.get_by_role("status")).to_have_text("Личная ссылка скопирована")
    assert p.evaluate("navigator.clipboard.readText()")==base+"/visit#"+order+"/"+code
    widths()
    print("Client OK")
    browser.close()
