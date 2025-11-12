import React from 'react'
import { useParams } from 'react-router-dom'

export default function MessagesPage(){
  const { id } = useParams()
  const [messages,setMessages]=React.useState([])
  const [text,setText]=React.useState('')
  const token=(localStorage.getItem('token')||'').replace(/[^\x00-\x7F]/g,'')

  React.useEffect(()=>{
    fetch(`/api/requests/${id}/messages`,{headers: token?{Authorization:'Bearer '+token}:{}}).then(async r=> r.ok? r.json():[])
      .then(setMessages).catch(()=>{})
    const es = new EventSource(`/api/stream?user_id=${encodeURIComponent(id)}&access_token=${encodeURIComponent(token)}`)
    es.onmessage = e => {
      try{ const d = JSON.parse(e.data); setMessages(m=>[...m,d]) }catch(e){ setMessages(m=>[...m,{text:e.data}]) }
    }
    return ()=>es.close()
  },[id])

  const send=async ()=>{
    if(!text) return
    const headers = {'Content-Type':'application/json'}
    if(token) headers.Authorization='Bearer '+token
    const res = await fetch(`/api/requests/${id}/messages`,{method:'POST',headers,body:JSON.stringify({text})})
    if(!res.ok) return alert('Ошибка')
    const m = await res.json()
    setMessages([...messages,m]); setText('')
  }

  return (
    <div className="card">
      <div style={{fontWeight:700}}>Диалог по заявке #{id}</div>
      <div style={{marginTop:12}} className="chat">
        {messages.map((m,i)=><div key={i} className={'bubble '+(m.user_id? '':'me')}>{m.user_name?m.user_name+': ':''}{m.text||m.message}</div>)}
      </div>
      <div style={{marginTop:12}} className="row">
        <input className="input" value={text} onChange={e=>setText(e.target.value)} placeholder="Написать сообщение..." />
        <button className="btn" onClick={send}>Отправить</button>
      </div>
    </div>
  )
}
