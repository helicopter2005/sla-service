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
            p.get_by_role('button',name='Инженеры',exact=True).click()
            p.get_by_role('button',name='Добавить',exact=True).click()
            p.get_by_label('Учётная запись инженера').locator('option',has_text='engineer').first.wait_for(state='attached')
        print(role,'OK')
        p.close()
    browser.close()
