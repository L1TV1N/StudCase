import React from 'react'
import { Link, useNavigate } from 'react-router-dom'

export default function AppShell({ children }){
  const [token,setToken] = React.useState(localStorage.getItem('token')||'')
  const [role,setRole] = React.useState(localStorage.getItem('role')||'')
  const nav = useNavigate()
  React.useEffect(()=>{
    const onStorage = ()=>{ setToken(localStorage.getItem('token')||''); setRole(localStorage.getItem('role')||'') }
    window.addEventListener('storage', onStorage)
    return ()=>window.removeEventListener('storage', onStorage)
  },[])
  const logout = ()=>{ localStorage.removeItem('token'); localStorage.removeItem('role'); setToken(''); setRole(''); nav('/login') }
  return (
    <div className="app">
      <aside className="sidebar">
        <div className="logo">STUDCASE</div>
        <nav className="nav">
          <Link to="/" className="nav-link">Главная</Link>
          <Link to="/requests" className="nav-link">Заявки</Link>
          <Link to="/templates" className="nav-link">Шаблоны</Link>
          <Link to="/profile" className="nav-link">Профиль</Link>
          {role==='admin' && <Link to="/admin" className="nav-link">Админ</Link>}
          <Link to="/settings" className="nav-link">Настройки</Link>
        </nav>
        <div className="sidebar-bottom">
          {token ? <button className="btn-ghost" onClick={logout}>Выйти</button> : <>
            <Link to="/login" className="nav-link small">Войти</Link>
            <Link to="/register" className="nav-link small">Регистрация</Link>
          </>}
        </div>
      </aside>
      <main className="main">
        {children}
      </main>
    </div>
  )
}
