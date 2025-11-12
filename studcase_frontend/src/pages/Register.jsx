import React from 'react'
import { useNavigate } from 'react-router-dom'

export default function Register({ onLogin }){
  const [email,setEmail]=React.useState('')
  const [password,setPassword]=React.useState('')
  const [full,setFull]=React.useState('')
  const [err,setErr]=React.useState('')
  const nav = useNavigate()

  const submit=async(e)=>{
    e.preventDefault(); setErr('')
    if(!email.includes('@')){ setErr('Введите корректный email'); return }
    if(password.length<6){ setErr('Пароль должен быть не менее 6 символов'); return }
    if(full.trim().length<2){ setErr('Укажите имя'); return }
    try{
      const res = await fetch('/api/auth/register',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({Email:email,Password:password,FullName:full})})
      const text = await res.text()
      if(!res.ok){ setErr(text||'Ошибка регистрации'); return }
      // auto login
      const lr = await fetch('/api/auth/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({Email:email,Password:password})})
      const lt = await lr.text(); let data=null
      try{ data=JSON.parse(lt) }catch(e){}
      if(!lr.ok || !data || !data.token){ setErr('Зарегистрированы, но автоматический вход не удался'); nav('/login'); return }
      localStorage.setItem('token', (data.token||'').replace(/[^\x00-\x7F]/g,''))
      localStorage.setItem('role', data.role||'student')
      nav('/')
    }catch(e){ setErr('Сетевая ошибка') }
  }

  return (
    <div className="card" style={{maxWidth:520,margin:'0 auto'}}>
      <div className="app-title">Регистрация</div>
      <p className="small">Быстрая регистрация — сразу войдём.</p>
      {err && <div className="error">{err}</div>}
      <form onSubmit={submit}>
        <div className="form-row"><input className="input" placeholder="ФИО" value={full} onChange={e=>setFull(e.target.value)} /></div>
        <div className="form-row"><input className="input" placeholder="Email" value={email} onChange={e=>setEmail(e.target.value)} /></div>
        <div className="form-row"><input className="input" type="password" placeholder="Пароль (min 6)" value={password} onChange={e=>setPassword(e.target.value)} /></div>
        <div className="row"><button className="btn">Зарегистрироваться</button></div>
      </form>
    </div>
  )
}
