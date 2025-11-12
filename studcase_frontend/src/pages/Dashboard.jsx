import React from 'react'
import { jsonPost } from '../lib/api'

export default function Dashboard(){
  const [quickLoading,setQuickLoading]=React.useState(false)
  const quickRequest=async(type)=>{
    setQuickLoading(true)
    try{
      const res = await jsonPost('/api/requests',{Type:type,Text:type+' — быстрый запрос'}) 
      if(!res.ok){ alert('Ошибка при создании'); setQuickLoading(false); return }
      alert('Заявка создана')
    }catch(e){ alert('Сеть'); }
    setQuickLoading(false)
  }
  return (
    <div>
      <div className="card">
        <div className="app-title">Добро пожаловать в СтудКейс</div>
        <div className="small">Интерфейс в стиле мессенджера. Можно создавать заявки, вести чат с деканатом и использовать шаблоны.</div>
      </div>

      <div className="card">
        <div style={{display:'flex',justifyContent:'space-between',alignItems:'center'}}>
          <div style={{fontWeight:700}}>Быстрая заявка</div>
          <div className="small">Одна кнопка — и заявка у деканата</div>
        </div>
        <div style={{marginTop:12}} className="row">
          <button className="btn" onClick={()=>quickRequest('Справка')} disabled={quickLoading}>{quickLoading?'Отправка...':'Справка (1 клик)'}</button>
          <button className="btn" onClick={()=>quickRequest('Академическая справка')} disabled={quickLoading}>Академическая</button>
          <button className="btn" onClick={()=>quickRequest('Общежитие')} disabled={quickLoading}>Общежитие</button>
        </div>
      </div>

      <div className="card">
        <div className="app-title">Советы</div>
        <div className="chat">
          <div className="bubble">Подсказки: при вводе текста заявки система предложит шаблон.</div>
          <div className="bubble me">Совет: используйте почту университета для быстрой обработки.</div>
        </div>
      </div>
    </div>
  )
}
