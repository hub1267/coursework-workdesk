"""Build the OpenAPI contract and Postman requests from the registered routes."""
import json,re
from pathlib import Path
src=Path('backend/internal/server/server.go').read_text()
routes=[('GET','/healthz'),('GET','/readyz'),('GET','/api/v1/auth/csrf'),('POST','/api/v1/auth/register'),('POST','/api/v1/auth/login')]
for paths,method in re.findall(r'range strings.Fields\("([^"]+)"\) \{\s*r\.(\w+)\(path,',src):
    routes.extend((method.upper(),'/api/v1'+p) for p in paths.split())
assert len(routes)>=43
schemas={}
def ref(k):return {'$ref':'#/components/schemas/'+k}
def obj(p):return {'type':'object','properties':p}
def array(v):return {'type':'array','items':v}
def string(**kw):return {'type':'string',**kw}
num={'type':'integer'}
def fields(s):
    out={}
    for k in s.split():
        v=string()
        if k.endswith('_id') or k=='id':v=string(pattern='^[0-9a-f]{24}$',nullable=k!='id')
        if k.endswith('_at'):v=string(format='date-time',nullable=True)
        if k=='active':v={'type':'boolean'}
        if k in ['specifications','changes']:v={'type':'object','additionalProperties':string() if k=='specifications' else True}
        if 'password' in k:v=string(format='password',writeOnly=True)
        out[k]=v
    return obj(out)
models={'User':'first_name last_name email department_id position role status last_login_at','Ticket':'number title description category_id author_id author_name assignee_id assignee_name asset_id priority status resolved_at closed_at','Asset':'inventory_number name hostname manufacturer model type serial_number location specifications notes department_id assigned_user_id status','Department':'name description','Category':'name description active','Comment':'ticket_id actor_id actor_name body','Event':'actor_id actor_name action changes ticket_id entity_type entity_id request_id'}
for k,s in models.items():
    schemas[k]=fields('id created_at updated_at '+s)
    schemas[k+'Page']=obj({'items':array(ref(k)),'pagination':ref('Pagination')})
for k,f,v in [('User','role','employee technician admin'),('User','status','active blocked'),('Ticket','status','new in_progress waiting resolved rejected closed'),('Ticket','priority','low medium high critical'),('Asset','type','laptop desktop monitor printer network other'),('Asset','status','in_stock assigned maintenance retired')]:
    schemas[k]['properties'][f]['enum']=v.split()
schemas['Pagination']=obj(dict.fromkeys('total_items total_pages page_size page'.split(),num))
schemas['Error']=obj({'error':obj(dict(fields('code message request_id')['properties'],details={'type':'object'}))})
schemas['Dashboard']=obj({**dict.fromkeys('assets users departments sessions critical'.split(),num),**dict.fromkeys('statuses categories created_at resolved_at'.split(),array(obj({'key':string(),'count':num}))),'events':array(ref('Event'))})
schemas['Health']=fields('status')
schemas['CSRF']=fields('token')
api={'openapi':'3.0.3','info':{'title':'Workdesk','version':'1.0.0','description':'Вход по cookie wd_session. Перед записью получите /api/v1/auth/csrf и передайте token в X-CSRF-Token с cookie wd_csrf. Встроенный Swagger делает это автоматически. Сотрудник видит только свои заявки и выданные устройства. Переходы описаны в docs/architecture/state.md.'},'paths':{},'components':{'schemas':schemas,'securitySchemes':{'session':{'type':'apiKey','name':'wd_session','in':'cookie'}}}}
post={'info':{'name':'Workdesk','schema':'https://schema.getpostman.com/json/collection/v2.1.0/collection.json'},'variable':[{'key':'baseUrl','value':'http://localhost:8080'}],'item':[]}
def content(s):return {'content':{'application/json':{'schema':s}}}
for method,path in routes:
    key=path.replace('/api/v1/','').replace('/{id}','').split('/')[-1]
    model={'tickets':'Ticket','assets':'Asset','users':'User','staff':'User','categories':'Category','departments':'Department','comments':'Comment','history':'Event','audit-logs':'Event','dashboard':'Dashboard','admin':'Dashboard','healthz':'Health','readyz':'Health','csrf':'CSRF','assignee':'Ticket','status':'Ticket' if '/tickets/' in path else 'User'}.get(key,'User')
    listing=method=='GET' and ('{id}' not in path or key in ('comments','history')) and key in 'tickets assets users staff categories departments comments history audit-logs'.split()
    params=[]
    if '{id}' in path:params.append({'in':'path','name':'id','required':True,'schema':string(pattern='^[a-f0-9]{24}$')})
    if listing:
        filters={'Ticket':'status priority category_id assignee_id asset_id view','Asset':'status type assigned_user_id department_id','User':'role status department_id','Event':'actor_id action entity_type entity_id'}.get(model,'')
        for k in ('page page_size q sort order date '+filters).split():
            v={'type':'integer','minimum':1,'maximum':100 if k=='page_size' else 1000000} if k.startswith('page') else string()
            if k=='date':v=string(format='date')
            if k=='order':v=string(enum=['asc','desc'])
            if k=='view':v=string(enum=['mine','assigned','done'])
            if k=='sort':v=string(enum='created_at updated_at number title priority name inventory_number last_name email status'.split())
            params.append({'in':'query','name':k,'schema':v})
    headers=[];body=None
    if method!='GET':
        headers=[{'key':'X-CSRF-Token','value':'{{csrf}}'}];params.append({'in':'header','name':'X-CSRF-Token','required':True,'schema':string()})
    if method in ('PATCH','POST') and key!='logout':
        keys={'profile':'first_name last_name position','register':'email password first_name last_name','login':'email password','password':'current_password new_password','assignee':'assignee_id','role':'role','status':'status','comments':'body','users':'first_name last_name position department_id role status','tickets':'title description category_id asset_id priority assignee_id'+(' status' if method=='PATCH' else '')}.get(key,models.get(model,''))
        body=fields(keys)
        for k in keys.split():
            if k in schemas[model]['properties']:body['properties'][k]=schemas[model]['properties'][k]
        body['additionalProperties']=False
        if method=='POST':body['required']={'tickets':'title description category_id','assets':'name inventory_number type','categories':'name','departments':'name'}.get(key,keys).split()
    code='204' if method=='DELETE' or key in ('logout','password') else '201' if method=='POST' and key!='login' else '200'
    desc='Администратор' if '/admin' in path or method=='DELETE' and model=='Asset' else 'Специалист или администратор' if key in ['staff','departments','assignee'] or model=='Asset' and method!='GET' or key=='status' else 'Все пользователи'
    if model=='Ticket' and method in ('POST','PATCH','DELETE'):desc+=' · сотрудник может менять или удалять только свою новую неназначенную заявку, назначение, статус и приоритет доступны поддержке.'
    op={'summary':method+' '+path,'description':desc,'parameters':params,'responses':{code:{'description':'Успешно',**(content(ref(model+('Page' if listing else ''))) if code!='204' else {})}}}
    if key not in ('login','csrf','register','readyz','healthz'):op['security']=[{'session':[]}]
    for status in (400,401,403,404,409,422,429,500,503):op['responses'][str(status)]={'description':'Ошибка запроса',**content(ref('Error'))}
    req={'method':method,'url':'{{baseUrl}}'+path.replace('{id}','{{id}}'),'header':headers}
    if body:
        op['requestBody']={'required':True,**content(body)}
        headers.append({'key':'Content-Type','value':'application/json'})
        req['body']={'mode':'raw','raw':json.dumps({k:'{{'+k+'}}' for k in body.get('required',keys.split())})}
    api['paths'].setdefault(path,{})[method.lower()]=op
    item={'name':op['summary'],'request':req}
    if key=='csrf':item['event']=[{'listen':'test','script':{'exec':['pm.collectionVariables.set("csrf",pm.response.json().token)'],'type':'text/javascript'}}]
    post['item'].append(item)
for name,data in [('openapi.yaml',api),('postman-collection.json',post)]:Path('docs/api/'+name).write_text(json.dumps(data,ensure_ascii=False,indent=2))
print(len(routes),'operations')
