import { join } from 'node:path';
import { tmpdir } from 'node:os';
import { chromium } from '@playwright/test';

const port = Number(process.env.ADMIN_DEMO_PORT ?? '8000');
const origin = `http://127.0.0.1:${port}/admin/`;
const output = process.env.ADMIN_SCREENSHOT_DIR || tmpdir();
const browser = await chromium.launch();
try {
  const page = await browser.newPage({
    viewport: { width: 1500, height: 950 },
    deviceScaleFactor: 2,
  });
  await page.goto(`${origin}user/login`);
  await page.getByPlaceholder('请输入用户名').fill('admin');
  await page
    .getByPlaceholder('请输入密码')
    .fill(process.env.ADMIN_DEMO_PASSWORD || 'ant.design');
  const agreement = page.getByRole('checkbox', { name: /阅读并同意/ });
  if (await agreement.isVisible()) await agreement.check();
  await page.getByRole('button', { name: /登\s*录/ }).click();
  await page.waitForURL(`${origin}dashboard/business`);
  await page.getByText('总用户', { exact: true }).first().waitFor();
  await page.screenshot({
    path: join(output, 'admin-menu-home.png'),
    fullPage: true,
  });
  await page.goto(`${origin}templates`);
  await page.getByText(/这些页面是模板自带的示例/).waitFor();
  await page.screenshot({
    path: join(output, 'admin-templates.png'),
    fullPage: true,
  });
  console.log(
    'menu',
    await page.locator('.ant-menu-root').first().textContent(),
  );
} finally {
  await browser.close();
}
