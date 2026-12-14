from pathlib import Path
import xml.etree.ElementTree as ET
import subprocess, json
root=Path("docs/architecture")
dest=root/'figures'
dest.mkdir(exist_ok=True)
def graph(key,title,data,direction='TB'):
    edges=[line.split('|') for line in data.splitlines()]
    names=list(dict.fromkeys(x for edge in edges for x in edge[:2]))
    ids={x:'n'+str(i) for i,x in enumerate(names)}
    dot=['digraph G{rankdir='+direction+';graph[bgcolor=white,pad=0.15,nodesep=0.4,ranksep=0.5];node[shape=box,style="filled,rounded",fontname="Arial",fontsize=16,fillcolor="#eef1ff",color="#4a59ae",fontcolor="#14224b",margin="0.16,0.12"];edge[fontname="Arial",fontsize=13,color="#354574",fontcolor="#203052"];']
    mer=['flowchart '+direction]
    for i,x in enumerate(names):
        shape='ellipse' if key=='use-case' and i not in (0,2,4,6) else 'box'
        dot.append(f'{ids[x]} [label="{x}",shape={shape}];')
        mer.append(f' {ids[x]}["{x}"]' if shape=='box' else f' {ids[x]}(["{x}"])')
    for a,b,l in edges:
        dot.append(f'{ids[a]} -> {ids[b]} [label="{l}"];')
        mer.append(f' {ids[a]} -->|{l}| {ids[b]}')
    dot.append('}')
    code='\n'.join(dot).encode()
    for ext in ['png','svg']:
        subprocess.run(['dot','-T'+ext,'-Gdpi=170','-o',str(dest/(key+'.'+ext))],input=code,check=True)
    layout=json.loads(subprocess.check_output(['dot','-Tjson'],input=code))
    doc=ET.Element('mxfile');page=ET.SubElement(doc,'diagram',name=title);base=ET.SubElement(ET.SubElement(page,'mxGraphModel'),'root')
    ET.SubElement(base,'mxCell',id='0');ET.SubElement(base,'mxCell',id='1',parent='0')
    h=float(layout['bb'].split(',')[-1])
    for n in layout['objects']:
        x,y=map(float,n['pos'].split(','));w=float(n['width'])*72;ht=float(n['height'])*72
        cell=ET.SubElement(base,'mxCell',id=n['name'],value=n['label'],vertex='1',parent='1',style='rounded=1;fillColor=#eef1ff;whiteSpace=wrap;')
        ET.SubElement(cell,'mxGeometry',x=str((x-w/2)*1.6+10),y=str((h-y-ht/2)*1.6+10),width=str(w*1.6),height=str(ht*1.6),attrib={'as':'geometry'})
    for i,(a,b,l) in enumerate(edges):
        cell=ET.SubElement(base,'mxCell',id='e'+str(i),value=l,edge='1',parent='1',source=ids[a],target=ids[b])
        ET.SubElement(cell,'mxGeometry',relative='1',attrib={'as':'geometry'})
    ET.ElementTree(doc).write(dest/(key+'.drawio'),encoding='utf-8')
    if key=='state':
        mer=['stateDiagram-v2',' [*] --> new']+[' '+a+' --> '+b for a,b,l in edges]+[' closed --> [*]',' rejected --> [*]']
    if key!='schema':(root/(key+'.md')).write_text('# '+title+'\n\n```mermaid\n'+'\n'.join(mer)+'\n```\n')
graph('context-diagram','C4. Контекст','''Сотрудник|Workdesk|свои обращения
Специалист|Workdesk|общая очередь и техника
Администратор|Workdesk|доступ и справочники''')
graph('container-diagram','C4. Контейнеры','''Браузер с React SPA|Nginx|HTTP
Nginx|Go API|JSON
Go API|MongoDB rs0|BSON''')
graph('component-diagram','Компоненты API','''Chi|Сессия и CSRF|проверка
Сессия и CSRF|Обработчик|пользователь
Обработчик|Правила предметной области|роль и состояние
Обработчик|Репозиторий|чтение или транзакция
Репозиторий|MongoDB|драйвер Go''')
graph('use-case','Варианты использования','''Гость|Зарегистрироваться|форма
Сотрудник|Создать заявку|в кабинете
Специалист|Принять заявку|в очереди
Администратор|Изменить роль|в панели
Сотрудник|Обсудить заявку|с автором
Специалист|Выдать устройство|в реестре
Администратор|Проверить аудит|в журнале''','LR')
graph('deployment','Развёртывание','''Браузер|Прокси на сервере|HTTPS
Прокси на сервере|web / Nginx|127.0.0.1 порт 8080
web / Nginx|api / Go|сеть Compose
api / Go|mongodb / rs0|TCP 27017
mongodb / rs0|mongo-data|том''')
graph('state','Состояния заявки','''new|in_progress|принять
new|rejected|отклонить
in_progress|waiting|уточнить
waiting|in_progress|продолжить
in_progress|resolved|решить
resolved|in_progress|вернуть
resolved|closed|закрыть''')
graph('schema','Модель MongoDB','''departments|users|1 : N
departments|assets|1 : N
users|assets|выдача 1 : N
users|tickets|автор 1 : N
users|tickets|исполнитель 1 : N
users|sessions|1 : N
users|audit_logs|1 : N
assets|tickets|1 : N
categories|tickets|1 : N
tickets|ticket_comments|1 : N
tickets|ticket_history|1 : N''')
seq=[]
for key,title,steps in [
 ('register','Регистрация',['POST auth/register','Проверка полей и bcrypt','Вставка пользователя','Уникальный email','201, роль employee']),
 ('login','Вход',['POST auth/login','Сверка bcrypt','Запись хеша токена','Сессия и аудит','200, HttpOnly cookie']),
 ('ticket','Создание заявки',['POST tickets','Проверка роли и ссылок','Счётчик и заявка','Фиксация истории и аудита','201, номер WD'])]:
    lines=['sequenceDiagram',' participant B as Браузер',' participant A as API',' participant D as MongoDB']
    pairs=['B->>A','A->>A','A->>D','D-->>A','A-->>B']
    lines+=[' '+p+': '+t for p,t in zip(pairs,steps)]
    seq.append('## '+title+'\n\n```mermaid\n'+'\n'.join(lines)+'\n```')
    graph(key,title,'\n'.join(f'{a}|{b}|{i+1}' for i,(a,b) in enumerate(zip(['Браузер']+steps,steps))))
(root/'sequence-diagrams.md').write_text('# Последовательности\n\n'+'\n\n'.join(seq))
