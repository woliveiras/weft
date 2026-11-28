import {expect,test} from '@playwright/test';

test('reviews, corrects and reopens a saved task draft',async ({page,request})=>{
  const headers={Authorization:'Bearer e2e-admin-token'};
  const graph={metadata:{id:'chat-correction',name:'Correction fixture'},spec:{nodes:[{id:'reader',runtime:{kind:'echo'},loop:{mode:'once'},tools:[]}]}};
  expect((await request.post('/api/v1/graphs',{headers,data:graph})).ok()).toBe(true);
  const created=await request.post('/api/v1/tasks',{headers,data:{title:'Correctable release checklist',request:'Check release notes.',outcome:'review',graphId:'chat-correction',graphVersion:1,nodeId:'reader'}});
  expect(created.ok()).toBe(true);
  const task=await created.json();
  const settings=await (await request.get('/api/v1/chat/settings',{headers})).json();
  expect((await request.put('/api/v1/chat/settings',{headers:{...headers,'If-Match':String(settings.revision)},data:{provider:'e2e',name:'fixture'}})).ok()).toBe(true);
  await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-admin-token'));
  await page.goto('/');
  await page.getByRole('textbox',{name:'Message',exact:true}).fill('Correct the release checklist draft to review dates.');
  await page.getByRole('button',{name:'Send',exact:true}).click();
  const review=page.getByRole('region',{name:'Task draft correction'});
  await expect(review).toContainText('Check release notes.');
  await expect(review).toContainText('Review the release dates.');
  await review.getByRole('button',{name:'Save draft correction'}).click();
  await expect(review).toContainText('Task draft revision 2 saved.');
  expect(await (await request.get('/api/v1/tasks/'+task.id,{headers})).json()).toMatchObject({request:'Review the release dates.',revision:2,status:'draft'});
  await review.getByRole('link',{name:'Open task draft'}).click();
  await expect(page).toHaveURL(new RegExp(task.id));
});

test('chooses a payload in the channel change review before saving a different recipient',async ({page,request})=>{
  const headers={Authorization:'Bearer e2e-admin-token'};
  const id='channel-route-fixture';
  expect((await request.post('/api/v1/graphs',{headers,data:{metadata:{id},spec:{
    nodes:['author','publisher'].map(id=>({id,runtime:{kind:'echo'},loop:{mode:'event'}})),
    channels:[{id:'edit',to:['author']},{id:'publish',to:['publisher'],types:['release.publish']}]}}})).ok()).toBe(true);
  const created=await request.post('/api/v1/tasks',{headers,data:{title:'Routable release draft',request:'Review notes.',outcome:'review',
    graphId:id,graphVersion:1,nodeId:'author',resultNodeId:'author',channelId:'edit',messageType:'release.edit',payloadJson:'{"custom":42}'}});
  expect(created.ok()).toBe(true);
  const task=await created.json();
  const settings=await (await request.get('/api/v1/chat/settings',{headers})).json();
  expect((await request.put('/api/v1/chat/settings',{headers:{...headers,'If-Match':String(settings.revision)},data:{provider:'e2e',name:'fixture'}})).ok()).toBe(true);
  await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-operator-token'));
  await page.goto('/');
  await page.getByRole('textbox',{name:'Message',exact:true}).fill('Route the release draft to the publishing queue.');
  await page.getByRole('button',{name:'Send',exact:true}).click();
  const review=page.getByRole('region',{name:'Task draft correction'});
  await expect(review).toContainText('edit → author');
  await expect(review).toContainText('publish → publisher');
  const save=review.getByRole('button',{name:'Save input route'});
  await expect(save).toBeDisabled();
  await review.getByLabel('Payload for the new recipient').selectOption('replace');
  await review.getByLabel('Replacement JSON').fill('{"edition":7}');
  await review.getByRole('button',{name:'Review payload choice'}).click();
  await expect(save).toBeEnabled();
  await page.reload();
  await expect(review.getByText('{"edition":7}',{exact:true}).last()).toBeVisible();
  expect(await (await request.get('/api/v1/tasks/'+task.id,{headers})).json()).toMatchObject({revision:1,channelId:'edit'});
  await save.click();
  await expect(review).toContainText('Task draft revision 2 saved');
  expect(await (await request.get('/api/v1/tasks/'+task.id,{headers})).json()).toMatchObject({revision:2,nodeId:'publisher',resultNodeId:'author',
    channelId:'publish',messageType:'release.publish',payloadJson:'{"edition":7}',status:'draft'});
});
