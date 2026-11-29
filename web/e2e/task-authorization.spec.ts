import {test,expect} from '@playwright/test';
const headers={Authorization:'Bearer e2e-admin-token'};

test('chooses and confirms a profile within the normal New task launch flow', async ({page}) => {
 const graphId='authorization-from-new-task';
 const graph={metadata:{id:graphId},spec:{task:{authorizationProfile:'manual'},nodes:[{id:'worker',runtime:{kind:'echo'},loop:{mode:'once'}}]}};
 expect((await page.request.post('/api/v1/graphs',{headers,data:graph})).status()).toBe(201);
 await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-admin-token'));
 await page.setViewportSize({width:390,height:844});
 await page.goto('/#/tasks/new');
 await page.getByRole('textbox',{name:'Request',exact:true}).fill('Read the fixture.');
 await page.getByRole('combobox',{name:'Workflow',exact:true}).selectOption(graphId);
 const profile=page.getByLabel('Task approval mode',{exact:true});
 await expect(profile.getByRole('option',{name:'Use workflow default (Manual)'})).toBeAttached();
 await expect(profile.getByRole('option',{name:'Assisted',exact:true})).toBeAttached();
 expect(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth)).toBe(true);
 await profile.selectOption('automatic');
 const writes:string[]=[];
 page.on('request',request=>{
  const path=new URL(request.url()).pathname;
  if(request.method()!=='GET'&&path.startsWith('/api/v1/tasks'))writes.push(`${request.method()} ${path}`);
 });
 const draftResponse=page.waitForResponse(r=>new URL(r.url()).pathname==='/api/v1/tasks'&&r.request().method()==='POST');
 const run=page.getByRole('button',{name:'Run task',exact:true});
 await run.click();
 const saved=await draftResponse;
 expect(saved.status()).toBe(201);
 const task=await saved.json();
 const review=page.getByRole('region',{name:'Launch review'});
 await expect(review).toContainText('Run task confirms Automatic');
 await expect(profile).toHaveValue('automatic');
 await expect(page.getByRole('button',{name:'Confirm authorization',exact:true})).toHaveCount(0);
 const taskURL=`/api/v1/tasks/${task.id}`;
 expect((await (await page.request.get(taskURL,{headers})).json()).status).toBe('draft');
 expect((await (await page.request.get(`${taskURL}/authorization`,{headers})).json()).record).toBeUndefined();
 expect(writes).toEqual(['POST /api/v1/tasks']);
 await run.click();
 await expect(page.getByRole('region',{name:'Task status',exact:true})).toContainText('Task status: succeeded');
 expect(writes).toEqual(['POST /api/v1/tasks',`PUT ${taskURL}/authorization`,`POST ${taskURL}/start`]);
 expect((await (await page.request.get(`${taskURL}/authorization`,{headers})).json()).record).toMatchObject({mode:'automatic',source:'task'});
});

test('keeps a new task as a draft when saving its selected profile fails', async ({page}) => {
 const graphId='authorization-before-start-failure';
 expect((await page.request.post('/api/v1/graphs',{headers,data:{metadata:{id:graphId},spec:{nodes:[{id:'worker',runtime:{kind:'echo'},loop:{mode:'once'}}]}}})).status()).toBe(201);
 await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-admin-token'));
 await page.goto(`/#/tasks/new?workflow=${graphId}`);
 await page.getByRole('textbox',{name:'Request',exact:true}).fill('Read the fixture.');
 await expect(page.getByRole('combobox',{name:'Workflow',exact:true})).toHaveValue(graphId);
 const profile=page.getByLabel('Task approval mode',{exact:true});
 await profile.selectOption('assisted');
 const creation=page.waitForResponse(r=>new URL(r.url()).pathname==='/api/v1/tasks'&&r.request().method()==='POST');
 const run=page.getByRole('button',{name:'Run task',exact:true});
 await run.click();
 const task=await (await creation).json();
 await expect(page.getByRole('region',{name:'Launch review'})).toContainText('Run task confirms Assisted');
 const authorizationURL=`/api/v1/tasks/${task.id}/authorization`;
 await page.route(`**${authorizationURL}`,route=>route.request().method()==='PUT'?route.abort():route.continue());
 const failure=page.waitForEvent('requestfailed',request=>request.method()==='PUT'&&request.url().endsWith(authorizationURL));
 await run.click();
 await failure;
 await expect(page.getByRole('alert').filter({hasText:/fetch|load/i})).toBeVisible();
 await expect(profile).toHaveValue('assisted');
 expect((await (await page.request.get(`/api/v1/tasks/${task.id}`,{headers})).json()).status).toBe('draft');
 expect((await (await page.request.get(authorizationURL,{headers})).json()).record).toBeUndefined();
});

test('confirms the selected profile in the existing environment preparation flow', async ({page}) => {
 const graphId='authorization-before-preparation';
 const graph={metadata:{id:graphId},spec:{environment:{image:'alpine:3.22'},nodes:[{id:'worker',runtime:{kind:'echo'},loop:{mode:'once'},isolation:{mode:'docker'}}]}};
 expect((await page.request.post('/api/v1/graphs',{headers,data:graph})).status()).toBe(201);
 await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-admin-token'));
 await page.goto('/#/tasks/new');
 await page.getByRole('textbox',{name:'Request',exact:true}).fill('Read the fixture.');
 await page.getByRole('combobox',{name:'Workflow',exact:true}).selectOption(graphId);
 await page.getByLabel('Task approval mode',{exact:true}).selectOption('manual');
 await page.getByRole('button',{name:'Run task',exact:true}).click();
 const preparation=page.getByRole('region',{name:'Review task environment preparation'});
 await preparation.getByRole('checkbox',{name:/I confirm Manual/}).check();
 await preparation.getByRole('button',{name:'Prepare task environment',exact:true}).click();
 await expect(page).toHaveURL(/#\/tasks\/tsk_/);
 await expect(page.getByRole('region',{name:'Task status',exact:true})).toContainText('Task status: environment_pending');
 const taskId=page.url().split('/').at(-1);
 const authorization=await (await page.request.get(`/api/v1/tasks/${taskId}/authorization`,{headers})).json();
 expect(authorization.record).toMatchObject({mode:'manual',source:'task'});
});

test('reviews task scope, confirms modes and preserves consent across reload', {tag: '@smoke'}, async({page})=>{
 const graph={metadata:{id:'authorization-flow'},spec:{nodes:[{id:'worker',runtime:{kind:'echo'},loop:{mode:'event'},tools:[]}],channels:[{id:'requests',to:['worker'],approval:true}]}};
 expect((await page.request.post('/api/v1/graphs',{headers,data:graph})).status()).toBe(201);
 const res=await page.request.post('/api/v1/tasks',{headers,data:{title:'Consent test',request:'Read the fixture',outcome:'freeform',graphId:'authorization-flow',graphVersion:1,nodeId:'worker',resultNodeId:'worker',channelId:'requests',messageType:'task.request',payloadJson:'{}'}});expect(res.status()).toBe(201);const task=await res.json();
 await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-admin-token'));await page.goto(`/#/tasks/${task.id}`);
 await page.locator('summary').filter({hasText:/^Access settings/}).click();
 const section=page.getByRole('region',{name:'Task authorization'});
 for(const mode of ['workspace','ask','full']){
  await section.getByLabel('Authorization mode',{exact:true}).selectOption(mode);
  await expect(section.getByRole('button',{name:'Confirm authorization'})).toBeDisabled();
  await section.getByRole('checkbox').check();await section.getByRole('button',{name:'Confirm authorization'}).click();
  await expect(section).toContainText(`Current mode: ${mode}`);await page.reload();await page.locator('summary').filter({hasText:/^Access settings/}).click();await expect(section).toContainText(`Current mode: ${mode}`);
 }
 await expect(page.getByRole('region',{name:'Launch review',exact:true})).toContainText('Full access');
 await page.getByRole('button',{name:'Run task',exact:true}).click();
 await expect(page.getByRole('heading',{name:'Needs your decision',exact:true})).toBeVisible();
 await page.getByRole('link',{name:'Settings & access',exact:true}).click();
 await section.getByLabel('Authorization mode',{exact:true}).selectOption('ask');await section.getByRole('checkbox').check();await section.getByRole('button',{name:'Confirm authorization'}).click();await expect(section).toContainText('Current mode: ask');
 await page.reload();await expect(section).toContainText('Current mode: ask');
 await page.getByRole('region',{name:'Task decisions'}).getByRole('button',{name:'Approve',exact:true}).click();
 await expect(page.getByRole('region',{name:'Task status',exact:true})).toContainText('Task status: succeeded');
 const auth=await (await page.request.get(`/api/v1/tasks/${task.id}/authorization`,{headers})).json();
 expect((await page.request.put(`/api/v1/tasks/${task.id}/authorization`,{headers:{...headers,'If-Match':String(auth.record.revision)},data:{mode:'full',scope:auth.scope,confirm:true}})).status()).toBe(409);
});

test('explains native shell restrictions when Workspace consent is rejected', async ({page}) => {
 const graph = {
  metadata: {id: 'authorization-native-shell'},
  spec: {nodes: ['process', 'kubernetes'].map(mode => ({
   id: mode,
   runtime: {kind: 'echo'},
   loop: {mode: 'once'},
   isolation: {mode},
   tools: [{name: 'check.run'}],
  }))},
 };
 expect((await page.request.post('/api/v1/graphs', {headers, data: graph})).status()).toBe(201);
 const res = await page.request.post('/api/v1/tasks', {headers, data: {
  title: 'Native shell consent',
  request: 'Read the fixture',
  outcome: 'freeform',
  graphId: graph.metadata.id,
  graphVersion: 1,
  nodeId: 'process',
 }});
 expect(res.status()).toBe(201);
 const task = await res.json();
 await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-admin-token'));
 await page.goto(`/#/tasks/${task.id}`);
 await page.locator('summary').filter({hasText:/^Access settings/}).click();
 const section = page.getByRole('region', {name: 'Task authorization'});
 await section.getByLabel('Authorization mode',{exact:true}).selectOption('workspace');
 await expect(section).toContainText('Process and Kubernetes isolation both use native shell');
 await section.getByRole('checkbox').check();
 await section.getByRole('button', {name: 'Confirm authorization'}).click();
 await expect(section).toContainText('use Ask for approval, Full access or Docker isolation');
 await expect(section).toContainText('Current mode: Ask for approval (default)');
});

test('saves the workflow default in the editor and reduces an inherited profile during a run',async({page})=>{
 const graphId='inherited-profile-flow';
 const create=await page.request.post('/api/v1/graphs',{headers,data:{metadata:{id:graphId},spec:{
  nodes:[{id:'worker',runtime:{kind:'echo'},loop:{mode:'event'}}],channels:[{id:'requests',to:['worker'],approval:true}]
 }}});
 expect(create.status()).toBe(201);
 await page.addInitScript(()=>localStorage.setItem('weftToken','e2e-admin-token'));
 await page.goto('/#/g/'+graphId+'/settings/task');
 await page.getByLabel('Default task authorization',{exact:true}).selectOption('automatic');
 const saved=page.waitForResponse(r=>r.url().endsWith('/api/v1/graphs/'+graphId)&&r.request().method()==='PUT');
 await page.getByRole('button',{name:'Save graph',exact:true}).click();
 expect((await saved).status()).toBe(200);
 const res=await page.request.post('/api/v1/tasks',{headers,data:{
  title:'Inherited launch',request:'Review this fixture',outcome:'freeform',graphId,graphVersion:2,nodeId:'worker',
  resultNodeId:'worker',channelId:'requests',messageType:'task.request',payloadJson:'{}'
 }});
 expect(res.status()).toBe(201);
 const task=await res.json();
 await page.goto('/#/tasks/'+task.id);
 await expect(page.getByRole('region',{name:'Launch review',exact:true})).toContainText('Inherited from workflow v2');
 await page.getByRole('button',{name:'Run task',exact:true}).click();
 await expect(page.getByRole('heading',{name:'Needs your decision',exact:true})).toBeVisible();
 const path='/api/v1/tasks/'+task.id+'/authorization';
 expect((await (await page.request.get(path,{headers})).json()).record).toMatchObject({source:'workflow',workflowVersion:2,mode:'automatic'});
 await page.getByRole('link',{name:'Settings & access',exact:true}).click();
 const section=page.getByRole('region',{name:'Task authorization'});
 await section.getByLabel('Authorization mode',{exact:true}).selectOption('assisted');
 await section.getByRole('checkbox').check();
 await section.getByRole('button',{name:'Confirm authorization'}).click();
 await expect(section).toContainText('Current mode: Assisted');
 await expect(section.locator('option[value="automatic"]')).toBeDisabled();
 await section.getByLabel('Authorization mode',{exact:true}).selectOption('manual');
 await section.getByRole('checkbox').check();
 await section.getByRole('button',{name:'Confirm authorization'}).click();
 await expect(section).toContainText('Current mode: Manual');
});
