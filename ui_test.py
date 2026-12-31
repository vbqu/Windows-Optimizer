"""Offline demo checks. Run with Python, Playwright and Chromium."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import os

with sync_playwright() as pw:
    browser = pw.chromium.launch(executable_path=os.getenv('CHROMIUM'))
    p = browser.new_page(viewport={'width': 1330, 'height': 950}, offline=True)
    p.set_default_timeout(4000)
    errors = []
    p.on('pageerror', lambda e: errors.append(str(e)))
    p.goto(Path(__file__).with_name('dashboard.html').resolve().as_uri())
    def click(action):
        p.click('[data-do="'+action+'"]')
    p.wait_for_function("document.getElementById('desc2')?.textContent.includes('RTX')")
    p.evaluate("Promise.all(document.getAnimations().map(a=>a.finished))")
    if os.getenv('SCREENSHOT'):
        p.screenshot(path='dashboard.png',full_page=True)
    assert p.is_disabled('#review')
    assert p.locator('[data-choice]:checked').count() == 0
    p.get_by_text("Disable menu animations",exact=True).click()
    p.check('[data-choice="5"]')
    assert p.inner_text('#review') == 'Optimize (2)'
    click('tab2')
    p.select_option('#plan','2')
    click('tab0')
    assert p.locator('[data-choice]:checked').count() == 2
    assert p.inner_text('#review') == 'Optimize (3)'
    click('review')
    preview = p.inner_text('#modal pre')
    assert 'Animate menus' in preview and 'Show menu shadows' in preview and 'High performance' in preview
    assert 'Animate tooltips' not in preview
    click('close')
    p.uncheck('[data-choice="5"]')
    assert p.inner_text('#review') == 'Optimize (2)'
    click('discard')
    assert p.is_disabled('#review')
    click('stage')
    assert '(5)' in p.inner_text('#review')
    click('review')
    assert 'Demo only' in p.inner_text('#modal')
    click('close')
    click('profile1')
    click('stage')
    assert '(7)' in p.inner_text('#review')
    click('tab1')
    click('save')
    click('reset')
    assert p.is_disabled('#review')
    click('load')
    assert '(6)' in p.inner_text('#review')
    click('tab2')
    p.select_option('#plan','3')
    p.select_option('#floor','2')
    assert p.input_value('#plan') == '0'
    click('tab4')
    click('temp')
    assert 'Demo only' in p.inner_text('#report')
    click('tab5')
    click('tab3')
    click('measure')
    assert p.is_disabled('#review')
    click('clear')
    click('tab0')
    click('gpu')
    assert p.inner_text('#desc2') == 'Monitoring off'
    for w in (360,390,768,1024,1280):
        p.set_viewport_size({'width':w,'height':800})
        for i in range(6):
            click('tab'+str(i))
            assert p.evaluate('document.documentElement.scrollWidth <= innerWidth'),(w,i)
    assert not errors,errors
    browser.close()
    print('UI passed')

# Optional loopback integration with the in-memory Go test adapter.
if os.getenv('BRIDGE_TEST'):
    import subprocess
    with sync_playwright() as pw:
        browser = pw.chromium.launch(executable_path=os.getenv('CHROMIUM'))
        for mode in ('dashboard', 'setup'):
            proc = subprocess.Popen(['go','test','-v','-run','^TestBrowserFixture$','.'],
                stdout=subprocess.PIPE,text=True, env=dict(os.environ,OPTIMIZER_FIXTURE=mode))
            try:
                url = next(line.strip() for line in proc.stdout if line.startswith('http://127.0.0.1:'))
                p = browser.new_page()
                p.set_default_timeout(6000)
                p.goto(url)
                if mode == 'dashboard':
                    p.get_by_text('Test processor').wait_for()
                    p.reload()
                    p.check('[data-choice="1"]')
                    p.check('[data-choice="5"]')
                    p.check('[data-extra="0"]')
                    p.check('[data-extra="1"]')
                    click('tab2')
                    p.select_option('#plan','2')
                    click('tab0')
                    click('review')
                    p.get_by_text('Changes applied and verified.').wait_for()
                    assert p.is_disabled('#review')
                    assert p.locator('[data-choice]:checked').count() == 0
                    assert p.locator('[data-extra]:checked').count() == 0
                    assert p.get_by_text('Show pointer shadow',exact=True).is_visible()
                    p.get_by_text('Enable menu animations',exact=True).click()
                    assert p.inner_text('#review') == 'Optimize (1)'
                    click('stage')
                    click('review')
                    p.get_by_text('Fixture received Gaming').wait_for()
                else:
                    click('install')
                    p.get_by_text('Installed',exact=True).wait_for()
                click('quit')
                assert proc.wait(timeout=8)==0
            finally:
                if proc.poll() is None:
                    proc.kill()
        browser.close()
        print('Bridge passed')
