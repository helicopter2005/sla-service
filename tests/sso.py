from check import password,call
from playwright.sync_api import sync_playwright
base='http://127.0.0.1:8100'
call(4,'v1/login','admin',401)
with sync_playwright() as pw:
    browser=pw.chromium.launch(channel='chrome',headless=True)
    for role in ['admin','dispatcher']:
        p=browser.new_page()
        p.set_default_timeout(12000)
        p.on('response',lambda r:print(r.url.split('?')[0],r.status) if '/v1/' in r.url else None)
        p.goto(base+'/'+role)
        p.locator('#username').fill(role)
        p.locator('#password').fill(password)
        p.locator('#kc-login').click()
        p.get_by_label('Отделение').wait_for()
        if role=='admin':
            p.get_by_role('button',name='Добавить',exact=True).click()
            address=p.get_by_role('combobox',name='Адрес отделения в Тюмени')
            address.fill('Республики 12')
            p.get_by_role('option',name='улица Республики, 12',exact=True).click()
            assert p.get_by_role('dialog').get_by_label('Широта').count()==0
            p.get_by_role('button',name='Назад',exact=True).click()
            p.get_by_role('button',name='Инженеры',exact=True).click()
            p.get_by_role('button',name='Добавить',exact=True).click()
            p.get_by_label('Как создать учётную запись').select_option('existing')
            p.get_by_label('Учётная запись инженера').locator('option',has_text='engineer').first.wait_for(state='attached')
        else:
            p.get_by_text("Отчёт SLA и загрузка инженеров",exact=True).click()
            p.get_by_role("button",name="Сформировать",exact=True).click()
            with p.expect_download() as dl:
                p.get_by_role("button",name="Excel",exact=True).click()
            import zipfile
            with zipfile.ZipFile(dl.value.path()) as z:
                assert 'xl/worksheets/sheet1.xml' in z.namelist()
            p.emulate_media(media="print")
            assert p.pdf().startswith(b"%PDF")
            p.emulate_media(media="screen")
            print("Excel and print OK")
            p.get_by_role("button",name="Склад",exact=True).click()
            p.get_by_role("columnheader",name="На складе").wait_for()
            p.get_by_role("columnheader",name="На руках").wait_for()
            p.set_viewport_size(dict(width=390,height=920))
            assert p.evaluate("document.documentElement.scrollWidth <= innerWidth")
        print(role,'OK')
        p.close()
    browser.close()
