"""Run from the repository root with python-docx, Pillow, LibreOffice and pdftotext."""
from pathlib import Path
import re, subprocess,tempfile
from PIL import Image
from docx import Document
from docx.shared import Cm,Pt,RGBColor
from docx.oxml import OxmlElement
from docx.oxml.ns import qn
from docx.enum.text import WD_TAB_ALIGNMENT,WD_TAB_LEADER

base=Path('docs/report')
src=(base/'Workdesk.md').read_text()
chunks=[]
for i,block in enumerate(re.split(r'(```.*?```)',src,flags=re.S)):
    chunks.extend([block] if i%2 else [x for x in re.split(r'\n\s*\n',block.strip()) if x])
titles=[s[2:] for s in chunks if s.startswith('# ')][3:]
def field(p,typ,code=None):
    f=OxmlElement('w:fldChar');f.set(qn('w:fldCharType'),typ);p.add_run()._r.append(f)
    if code:
        x=OxmlElement('w:instrText');x.set(qn('xml:space'),'preserve');x.text=' '+code+' ';p.add_run()._r.append(x)
        field(p,'separate')
def add_cover(d, content):
    """Match the college letterhead using the template margins."""
    section = d.sections[0]
    section.header_distance = Cm(1.25)
    section.left_margin = section.right_margin = Cm(2)
    hp = section.header.paragraphs[0]
    hp.alignment = 1
    hp.style = 'Normal'
    hp.paragraph_format.line_spacing = 1
    hp.paragraph_format.space_after = Pt(0)
    field(hp,'begin','PAGE')
    field(hp,'end')
    logo, speciality, title, author, group, student, reviewer, teacher, city = content
    def line(text='', *, align=0, size=14, top=0, left=0, spacing=1.5, bold=False, italic=False):
        p = d.add_paragraph()
        p.alignment = align
        fmt = p.paragraph_format
        fmt.left_indent = Cm(left)
        fmt.space_before = Pt(top)
        fmt.space_after = Pt(0)
        fmt.line_spacing = spacing
        run = p.add_run(text)
        run.font.size = Pt(size)
        run.bold = bold
        run.italic = italic
        return p
    name, file = re.fullmatch(r'!\[(.+)\]\((.+)\)',logo).groups()
    img = line(spacing=1.05).add_run().add_picture(str(base/file), width=5917565, height=1087120)
    img._inline.docPr.set('descr',name)
    line(speciality, spacing=1.15, bold=True, italic=True, top=7)
    line(title.removeprefix('# '), align=1, size=18, top=111, bold=True)
    line(author, left=10.5, top=56)
    label, value = group.rsplit(' ',1)
    line(label+' ', left=10.5).add_run(value).bold = True
    surname, first, patronymic = student.rsplit(" ", 2)
    p = line(f"{surname}\n{first} {patronymic}", left=11.5)
    p.paragraph_format.first_line_indent = Cm(-1)
    line(reviewer, left=10.5, top=24)
    line(teacher, align=2, spacing=1.15, top=2)
    line(city, align=1, spacing=1, top=70)

def build(pages):
    d=Document()
    s=d.sections[0];s.page_width=Cm(21);s.page_height=Cm(29.7);s.top_margin=s.bottom_margin=Cm(2)
    for st,size in [('Normal',14),('Heading 1',16),('Heading 2',14)]:
        f=d.styles[st];f.font.name='Times New Roman';f.font.size=Pt(size);f.font.color.rgb=RGBColor.from_string('000000')
        f.paragraph_format.space_before=Pt(0);f.paragraph_format.space_after=Pt(5 if st=='Normal' else 10);f.paragraph_format.line_spacing=1.5 if st=='Normal' else 1.1
        for a in list(f.element.rPr.rFonts.attrib):
            if 'theme' in a.lower():del f.element.rPr.rFonts.attrib[a]
    fi=ti=0;last='';caption=['Этапы работы','Риски при обработке заявок','Возможности систем поддержки','Функциональные требования','Условия приёмки','Выборка маршрутов API','Контроль целостности','Индексы справочников и операций','Состояние клиента','Поля журнала','Меры защиты','Уровни проверки','Итоги сценариев','Время отклика на локальном стенде']
    start = chunks.index('# Задание на курсовую работу')
    add_cover(d, chunks[:start])
    if not pages:
        d.save(base/"Титульный лист.docx")
    body = d.add_section()
    body.left_margin = Cm(3)
    body.right_margin = Cm(1.5)
    body.header_distance = Cm(1.27)
    body.header.is_linked_to_previous = False
    body.footer.is_linked_to_previous = False
    fp = body.footer.paragraphs[0]
    fp.alignment = 1
    field(fp, 'begin', 'PAGE')
    field(fp, 'end')
    for c in chunks[start:]:
        if c.startswith('# '):
            title=c[2:];p=d.add_heading(title,1);p.paragraph_format.page_break_before=bool(last)
            if title=='Содержание':
                for i,t in enumerate(titles):
                    p=d.add_paragraph();f=p.paragraph_format;f.line_spacing=1.15;f.space_after=Pt(4)
                    f.tab_stops.add_tab_stop(Cm(16.35),WD_TAB_ALIGNMENT.RIGHT,WD_TAB_LEADER.DOTS)
                    if i==0:field(p,'begin',r'TOC \o "1-1" \h \z')
                    p.add_run(t+'\t'+str(pages.get(t,1))).font.size=Pt(12)
                field(p,'end')
                # Keep the table of contents out of its own outline.
                h=d.paragraphs[-len(titles)-1];h.style='Normal';h.runs[0].bold=True;h.runs[0].font.size=Pt(16)
        elif c.startswith('## '):
            p=d.add_heading(c[3:],2);p.paragraph_format.page_break_before=not last.startswith('# ')
        elif c.startswith('!['):
            title,file=re.match(r'!\[(.+)\]\((.+)\)',c).groups()
            file=base/file;w,h=Image.open(file).size
            p=d.add_paragraph();p.alignment=1;p.paragraph_format.line_spacing=1;p.paragraph_format.keep_with_next=True
            height=15 if 'mobile' in str(file) else 8.6
            p.add_run().add_picture(str(file),width=Cm(min(16.4,height*w/h)))
            fi+=1;p=d.add_paragraph();p.alignment=1;p.paragraph_format.line_spacing=1.1;p.add_run(f'Рисунок {fi}. '+title).font.size=Pt(12)
        elif c.startswith('|'):
            p=d.add_paragraph();p.paragraph_format.keep_with_next=True;p.paragraph_format.line_spacing=1.1
            p.add_run(f'Таблица {ti+1}. '+caption[ti]).font.size=Pt(12);ti+=1
            rows=[[v.strip() for v in x.strip('|').split('|')] for x in c.splitlines() if not x.startswith('|---')]
            t=d.add_table(rows=0,cols=len(rows[0]));t.style='Table Grid';t.autofit=False
            widths={6:[7.8,3,5.7],13:[10,6.5],10:[6,10.5],11:[5.5,11],4:[3.8,6.1,3.2,3.4]}.get(ti)
            if widths:
                for col,width in zip(t.columns,widths):col.width=Cm(width)
            for i,row in enumerate(rows):
                tr=t.add_row();tr._tr.get_or_add_trPr().append(OxmlElement('w:cantSplit'))
                if not i:tr._tr.get_or_add_trPr().append(OxmlElement('w:tblHeader'))
                for cell,v in zip(tr.cells,row):
                    p=cell.paragraphs[0];p.paragraph_format.line_spacing=1.05;p.paragraph_format.space_before=Pt(4);p.paragraph_format.space_after=Pt(4)
                    r=p.add_run(v);r.bold=not i;r.font.size=Pt(11.5)
            d.add_paragraph().paragraph_format.line_spacing=Pt(3)
        elif c.startswith(chr(96)*3):
            p=d.add_paragraph();p.paragraph_format.line_spacing=1.1;r=p.add_run('\n'.join(c.splitlines()[1:-1]));r.font.name='Courier New';r.font.size=Pt(10)
        else:
            p=d.add_paragraph();r=p.add_run(c)
            if c.startswith('['):r.font.size=Pt(12);p.paragraph_format.line_spacing=1.15
            else:p.alignment=3;p.paragraph_format.first_line_indent=Cm(1.25)
        last=c
    d.save(base/'Workdesk.docx')
    with tempfile.TemporaryDirectory() as prof:
        subprocess.run(['soffice','-env:UserInstallation='+Path(prof).as_uri(),'--headless','--convert-to','pdf','--outdir',str(base),str(base/'Workdesk.docx')],check=True)
    txt=subprocess.check_output(['pdftotext','-layout',str(base/'Workdesk.pdf'),'-']).decode().split('\f')
    print([(i+1,len(t.strip()),t.strip()[:16]) for i,t in enumerate(txt) if 0<len(t.strip())<450])
    return {t:next((i+1 for i,p in enumerate(txt) if i>=3 and ' '.join(p.split()).startswith(t)),0) for t in titles}
pages=build({})
print(build(pages))
