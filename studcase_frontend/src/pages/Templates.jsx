import React from 'react'

export default function Templates(){
  const [templates,setTemplates]=React.useState([])
  const [name,setName]=React.useState('')
  const [text,setText]=React.useState('')

  React.useEffect(()=>{ fetch('/api/templates').then(r=>r.ok?r.json():[]).then(setTemplates).catch(()=>{}) },[])

  const save=async ()=>{
    const res = await fetch('/api/admin/templates',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({Name:name,TemplateText:text})})
    if(!res.ok){ alert('Ошибка'); return }
    alert('Шаблон сохранён'); setName(''); setText('')
    const t = await fetch('/api/templates'); if(t.ok) setTemplates(await t.json())
  }

  return (
    <div>
      <div className="card">
        <div style={{fontWeight:700}}>Редактор шаблонов</div>
        <div className="form-row"><input className="input" placeholder="Название шаблона" value={name} onChange={e=>setName(e.target.value)} /></div>
        <div className="form-row"><textarea className="input" rows="6" placeholder="Текст шаблона, можно {{FullName}}" value={text} onChange={e=>setText(e.target.value)} /></div>
        <div className="row"><button className="btn" onClick={save}>Сохранить шаблон</button></div>
      </div>

      <div className="card">
        <div style={{fontWeight:700}}>Существующие шаблоны</div>
        {templates.length===0 && <div className="small">Шаблонов нет</div>}
        {templates.map(t=>(
          <div key={t.ID} className="template-card">
            <div style={{fontWeight:700}}>{t.Name}</div>
            <div className="small">{t.TemplateText}</div>
          </div>
        ))}
      </div>
    </div>
  )
}
