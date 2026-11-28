import {expect,test} from '@playwright/test';

test('shared cleanup retains a newly referenced generation and reopens per-item receipts',async({page,request})=>{
  const headers={Authorization:'Bearer e2e-admin-token'};
  const settings=await (await request.get('/api/v1/chat/settings',{headers})).json();
  expect((await request.put('/api/v1/chat/settings',{headers:{...headers,'If-Match':String(settings.revision)},data:{provider:'e2e',name:'fixture'}})).ok()).toBe(true);
  await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-admin-token'));
  await page.goto('/');
  await page.getByRole('textbox',{name:'Message',exact:true}).fill('Which shared generations can I clean?');
  await page.getByRole('button',{name:'Send',exact:true}).click();
  await expect(page.getByText(/shared_reviewone · eligible/)).toBeVisible();
  await expect(page.getByText(/shared_reviewtwo · eligible/)).toBeVisible();
  await expect(page.getByRole('region',{name:'Shared environment cleanup'})).toHaveCount(0);
  await page.getByRole('textbox',{name:'Message',exact:true}).fill('Clean shared_reviewone and shared_reviewtwo.');
  await page.getByRole('button',{name:'Send',exact:true}).click();
  const review=page.getByRole('region',{name:'Shared environment cleanup'});
  await expect(review).toContainText('weft-shared/shared_reviewtwo:ready-user');
  expect((await request.post('/api/v1/graphs',{headers,data:{metadata:{id:'cleanup-reference'},spec:{nodes:[{id:'reader',runtime:{kind:'echo'},
    isolation:{mode:'docker',image:'weft-shared/shared_reviewtwo:ready-user'}}]}}})).ok()).toBe(true);
  await review.getByRole('button',{name:'Remove selected generations'}).click();
  await expect(review.getByRole('listitem').filter({hasText:'shared_reviewone'})).toContainText('removed');
  await expect(review.getByRole('listitem').filter({hasText:'shared_reviewtwo'})).toContainText('in use');
  await page.reload();
  await expect(review).toContainText('Cleanup finished with retained or unconfirmed items.');
  const result=await request.post('/api/v1/environments/cleanup',{headers,data:{dryRun:true,generations:['shared_reviewone','shared_reviewtwo']}});
  expect(result.ok()).toBe(true);
  expect((await result.json()).generations).toMatchObject([{id:'shared_reviewone',missing:true},{id:'shared_reviewtwo',eligible:false,usedBy:['definition:cleanup-reference']}]);
});
