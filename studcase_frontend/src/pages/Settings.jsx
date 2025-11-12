import React from 'react'

export default function Settings(){
  const [push,setPush]=React.useState(false)
  const [mfa,setMfa]=React.useState(false)
  const enablePush = async ()=>{
    if('serviceWorker' in navigator){ 
      try{ await navigator.serviceWorker.register('/sw.js'); alert('ServiceWorker зарегистрирован (демо)'); setPush(true) }catch(e){ alert('Ошибка') }
    }else alert('Не поддерживается')
  }
  return (
    <div>
      <div className="card"><div style={{fontWeight:700}}>Настройки</div>
        <div style={{marginTop:10}} className="row"><div><b>Push-уведомления</b><div className="small">Получать уведомления о статусах заявок</div></div><div style={{marginLeft:10}}><button className="btn" onClick={enablePush}>Включить</button></div></div>
        <div style={{marginTop:10}} className="row"><div><b>Двухфакторная аутентификация (MFA)</b><div className="small">Код на email</div></div><div style={{marginLeft:10}}><button className="btn" onClick={()=>setMfa(!mfa)}>{mfa?'Отключить':'Включить'}</button></div></div>
      </div>
    </div>
  )
}
