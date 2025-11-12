import React from 'react';
import { Routes, Route, Link, Navigate } from 'react-router-dom';
import Login from './pages/Login';
import Register from './pages/Register';
import Profile from './pages/Profile';
import Home from './pages/Home';
import Admin from './pages/Admin';
import Dashboard from './pages/Dashboard';
import Notifications from './components/Notifications';
import { getToken, logout, getRole } from './utils/auth';

function PrivateRoute({children, roles}) {
  const t = getToken();
  if(!t) return <Navigate to='/login' />;
  if(roles && roles.length>0) {
    const r = getRole();
    if(!roles.includes(r)) return <Navigate to='/' />;
  }
  return children;
}

export default function App(){
  const token = getToken();
  return (<div>
    <nav className='nav'>
      <div className='nav-left'><Link to='/'>StudCase</Link></div>
      <div className='nav-right'>
        {!token ? <>
          <Link to='/login'>Login</Link>
          <Link to='/register'>Register</Link>
        </> : <>
          <Link to='/dashboard'>Dashboard</Link>
          <Link to='/profile'>Profile</Link>
          <Link to='/admin'>Admin</Link>
          <button className='btn-ghost' onClick={()=>{logout();window.location.href='/login'}}>Logout</button>
        </>}
      </div>
    </nav>
    <Notifications/>
    <main className='container'>
      <Routes>
        <Route path='/' element={<Home/>}/>
        <Route path='/login' element={<Login/>}/>
        <Route path='/register' element={<Register/>}/>
        <Route path='/profile' element={<PrivateRoute><Profile/></PrivateRoute>}/>
        <Route path='/dashboard' element={<PrivateRoute><Dashboard/></PrivateRoute>}/>
        <Route path='/admin' element={<PrivateRoute roles={['admin','superadmin']}><Admin/></PrivateRoute>}/>
      </Routes>
    </main>
  </div>)
}
