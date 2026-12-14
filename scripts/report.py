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
def build(pages):
    d=Document()
    s=d.sections[0];s.page_width=Cm(21);s.page_height=Cm(29.7);s.left_margin=Cm(3);s.right_margin=Cm(1.5);s.top_margin=s.bottom_margin=Cm(2)
    s.different_first_page_header_footer=True
    fp=s.footer.paragraphs[0];fp.alignment=1;field(fp,'begin','PAGE');field(fp,'end')
    for st,size in [('Normal',14),('Heading 1',16),('Heading 2',14)]:
        f=d.styles[st];f.font.name='Times New Roman';f.font.size=Pt(size);f.font.color.rgb=RGBColor.from_string('000000')
        f.paragraph_format.space_before=Pt(0);f.paragraph_format.space_after=Pt(5 if st=='Normal' else 10);f.paragraph_format.line_spacing=1.5 if st=='Normal' else 1.1
        for a in list(f.element.rPr.rFonts.attrib):
            if 'theme' in a.lower():del f.element.rPr.rFonts.attrib[a]
    fi=ti=0;cover=True;last='';caption=['Этапы работы','Риски при обработке заявок','Возможности систем поддержки','Функциональные требования','Условия приёмки','Выборка маршрутов API','Контроль целостности','Индексы справочников и операций','Состояние клиента','Поля журнала','Меры защиты','Уровни проверки','Итоги сценариев','Время отклика на локальном стенде']
    for ix,c in enumerate(chunks):
        if c.startswith('# Задание'):cover=False
        if cover:
            p=d.add_paragraph();p.alignment=1 if ix not in (5,6) else 2
            p.paragraph_format.space_before=Pt({2:78,3:22,5:62,7:85}.get(ix,3))
            r=p.add_run(c.removeprefix('# '));r.bold=ix in (2,3,4);r.font.size=Pt(17 if ix==2 else 14)
        elif c.startswith('# '):
            title=c[2:];p=d.add_heading(title,1);p.paragraph_format.page_break_before=True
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
