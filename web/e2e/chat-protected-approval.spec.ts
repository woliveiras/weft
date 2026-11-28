import {expect,test} from '@playwright/test';

test('inspects a tool request inside Chat and verifies its native decision',async({page,request})=>{
  const headers={Authorization:'Bearer e2e-admin-token'};
  const settings=await (await request.get('/api/v1/chat/settings',{headers})).json();
  expect((await request.put('/api/v1/chat/settings',{headers:{...headers,'If-Match':String(settings.revision)},data:{provider:'e2e',name:'fixture'}})).ok()).toBe(true);
  await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-operator-token'));
  await page.goto('/');
  await page.getByRole('textbox',{name:'Message',exact:true}).fill('Reject the release notes tool request.');
  await page.getByRole('button',{name:'Send',exact:true}).click();
  const review=page.getByRole('region',{name:'Reject request apr_reviewtool'});
  await expect(review.getByRole('button',{name:'Reject request',exact:true})).toBeDisabled();
  await review.getByRole('button',{name:'Inspect request details'}).click();
  await expect(review.getByLabel('Protected request details')).toContainText('fixture-review.md');
  const before=await request.get('/api/v1/approvals?graph=reviewtool',{headers});
  expect((await before.json())[0].status).toBe('pending');
  await review.getByRole('button',{name:'Reject request',exact:true}).click();
  await expect.poll(async()=> (await (await request.get('/api/v1/approvals?graph=reviewtool',{headers})).json())[0].status).toBe('rejected');
  await page.reload();
  await expect(review.getByRole('button',{name:'Inspect request details'})).toHaveCount(0);
  await expect(review).toContainText('Rejection recorded.');
});
