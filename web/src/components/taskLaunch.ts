import type {AuthorizationProfile,TaskAuthorization,TaskInput,TaskReview} from '../api/tasks';
import type {BudgetView,Graph} from '../api/types';

export interface TaskLaunchReview {
 review:TaskReview;
 authorization:TaskAuthorization;
 budget:{taskRunBudgetMicros:number;currency:string;budgets:BudgetView[]};
 workspace?:Graph['spec']['workspace'];
}
/** Compare effective editable input independently from server revision and authorization hashes. */
export function taskInputIdentity(input:TaskInput):string {
 return JSON.stringify({
  repositories:input.repositories?.map(r=>[r.alias,r.projectId,r.baseCommit,r.sourceRef||"",r.scmConnection||"",r.repository||"",r.targetBranch||"",r.connectionRevision||"",r.checks?.map(c=>[c.name,c.command,c.cwd||"",c.timeoutSec||0])||[],r.requiredChecks||[]]),
  title:input.title,request:input.request,outcome:input.outcome,graphId:input.graphId,graphVersion:input.graphVersion,
  nodeId:input.nodeId,resultNodeId:input.resultNodeId||input.nodeId,projectId:input.projectId||'',baseCommit:input.baseCommit||'',
  executionMode:input.executionMode||'workflow',scmConnection:input.scmConnection||'',channelId:input.channelId||'',
  messageType:input.messageType||'',payloadJson:input.payloadJson||'',
  source:input.source?{kind:input.source.kind,connectionId:input.source.connectionId,reference:input.source.reference,cloudId:input.source.cloudId||''}:undefined,
 });
}
/** Compare only acknowledged, visible facts; volatile inspection timestamps do not grant consent. */
export function taskLaunchIdentity(value:TaskLaunchReview,profile?:AuthorizationProfile):string|undefined {
 const {review,authorization,budget}=value;
 const record=authorization.record;
 if(budget.budgets.some(item=>item.reached||item.paused||item.invalid)||!authorization.scope||!review.task.id||!review.task.revision||record&&(record.taskId!==review.task.id||!profile&&record.scope!==authorization.scope))return undefined;
 return JSON.stringify({
  task:review.task.id,revision:review.task.revision,input:taskInputIdentity(review.task),scope:authorization.scope,
  mode:profile??record?.mode??authorization.workflowProfile??'ask',recordScope:record?.scope,recordRevision:record?.revision,
  workflow:review.currentGraphVersion,environment:review.environmentDefinition,
  project:review.project?.id,workspace:review.workspacePath,workflowWorkspace:value.workspace,agents:review.agents,
  grants:review.grants,model:review.model,isolation:review.isolation,
  budget:{taskRunBudgetMicros:budget.taskRunBudgetMicros,currency:budget.currency,budgets:budget.budgets.map(item=>({scope:item.scope,id:item.id,currency:item.currency,limitMicros:item.limitMicros,reached:item.reached,paused:item.paused,invalid:item.invalid}))},
 });
}
