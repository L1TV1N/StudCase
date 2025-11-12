import React from 'react'
import { jsonGet } from '../lib/api'

export default function Requests(){
  const [reqs,setReqs]=React.useState([])
  const [text,setText]=React.useState('')
  const [type,setType]=React.useState('')
  const [templates,setTemplates]=React.useState([])
  const [notify,setNotify]=React.useState([])
  const token=(localStorage.getItem('token')||'').replace(/[^\x00-\x7F]/g,'')

  React.useEffect(()=>{
    fetch('/api/requests',{headers: token?{Authorization:'Bearer '+token}:{}}).then(async r=> r.ok? r.json(): [])
      .then(setReqs).catch(()=>{})
    fetch('/api/templates').then(r=>r.ok? r.json():[]).then(setTemplates).catch(()=>{})
    const es = new EventSource(`/api/stream?user_id=0&access_token=${encodeURIComponent(token)}`)
    es.onmessage = e => setNotify(n=>[e.data,...n].slice(0,8))
    es.onerror = e => console.warn('SSE error', e)
    return ()=>es.close()
  },[])

  const create=async ()=>{
    if(!text) return alert('Введите текст')
    const headers = {'Content-Type':'application/json'}
    if(token) headers.Authorization = 'Bearer '+token
    const res = await fetch('/api/requests',{method:'POST',headers,body:JSON.stringify({Type:type||'Другое',Text:text})})
    if(!res.ok){ alert(await res.text()); return }
    const data = await res.json()
    setReqs([data,...reqs]); setText('')
  }

  const handleFile = async (e, id)=>{
    const file = e.target.files[0]; if(!file) return
    const fd = new FormData(); fd.append('file', file)
    const headers = {}
    if(token) headers.Authorization='Bearer '+token
    const res = await fetch(`/api/requests/${id}/files`,{method:'POST',headers,body:fd})
    if(!res.ok) alert('Ошибка загрузки')
    else alert('Файл загружен')
  }

  return (
    <div>
      <div className="card">
        <div style={{display:'flex',justifyContent:'space-between',alignItems:'center'}}>
          <div style={{fontWeight:700}}>Создать заявку</div>
          <div className="small">Подсказка: выбирайте шаблон или введите текст</div>
        </div>

        <div style={{marginTop:10}} className="form-row">
          <select className="input" value={type} onChange={e=>{ setType(e.target.value); const tpl = templates.find(t=>t.Name===e.target.value); if(tpl) setText(tpl.TemplateText) }}>
            <option value="">— выбрать шаблон —</option>
            {templates.map(t=> <option key={t.ID} value={t.Name}>{t.Name}</option>)}
          </select>
        </div>

        <div className="form-row"><textarea className="input" rows="5" placeholder="Текст заявки" value={text} onChange={e=>setText(e.target.value)} /></div>
        <div className="row"><button className="btn" onClick={create}>Отправить</button></div>
      </div>

      <div className="card">
        <div style={{fontWeight:700}}>Уведомления</div>
        {notify.length===0 && <div className="small">Нет новых уведомлений</div>}
        {notify.map((n,i)=><div key={i} className="bubble">{n}</div>)}
      </div>

      <div className="card">
        <div style={{fontWeight:700}}>Ваши заявки</div>
        {reqs.length===0 && <div className="small">Список пуст</div>}
        {reqs.map(r=>(
          <div key={r.ID} className="card" style={{marginTop:8}}>
            <div style={{display:'flex',justifyContent:'space-between'}}>
              <div><b>#{r.ID}</b> {r.Type}</div>
              <div className="small">{r.Status||'pending'}</div>
            </div>
            <div style={{marginTop:8}}>{r.Text}</div>
            <div style={{marginTop:8}}>
              <label className="small">Прикрепить файл: <input type="file" onChange={(e)=>handleFile(e,r.ID)} /></label>
              <div style={{marginTop:8}}><a href={`/api/requests/${r.ID}/pdf`} target="_blank" rel="noreferrer">Сформировать PDF</a></div>
              <div style={{marginTop:8}}><a href={`/requests/${r.ID}/messages`}>Открыть диалог</a></div>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
