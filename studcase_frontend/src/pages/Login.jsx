import React from 'react'
import { useNavigate } from 'react-router-dom'
import { jsonPost } from '../lib/api'

export default function Login(){
  const [email,setEmail]=React.useState('')
  const [password,setPassword]=React.useState('')
  const [err,setErr]=React.useState('')
  const nav = useNavigate()

  const submit=async(e)=>{
    e.preventDefault(); setErr('')
    if(!email.includes('@')){ setErr('Введите корректный email'); return }
    if(password.length<4){ setErr('Пароль слишком короткий'); return }
    try{
      const res = await fetch('/api/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({Email:email,Password:password})})
      const text = await res.text()
      let data=null
      try{ data=JSON.parse(text) }catch(e){}
      if(!res.ok){ setErr(data?.message||text||'Ошибка'); return }
      localStorage.setItem('token', (data.token||'').replace(/[^\x00-\x7F]/g,''))
      localStorage.setItem('role', data.role||'student')
      nav('/')
    }catch(e){ setErr('Сетевая ошибка') }
  }

  return (
    <div className="card" style={{maxWidth:520,margin:'0 auto'}}>
      <div className="app-title">Вход</div>
      <p className="small">Войдите в систему используя почту университета.</p>
      {err && <div className="error">{err}</div>}
      <form onSubmit={submit}>
        <div className="form-row"><input className="input" placeholder="Email" value={email} onChange={e=>setEmail(e.target.value)} /></div>
        <div className="form-row"><input className="input" type="password" placeholder="Пароль" value={password} onChange={e=>setPassword(e.target.value)} /></div>
        <div className="row"><button className="btn">Войти</button></div>
      </form>
    </div>
  )
}
