import React from 'react'
export default function Profile(){
  const [profile,setProfile]=React.useState(null)
  const [editing,setEditing]=React.useState(false)
  const token=(localStorage.getItem('token')||'').replace(/[^\x00-\x7F]/g,'')

  React.useEffect(()=>{ fetch('/api/profile',{headers: token?{Authorization:'Bearer '+token}:{}}).then(async r=> r.ok? r.json():null).then(setProfile).catch(()=>{}) },[])
  const save=async ()=>{ const headers={'Content-Type':'application/json'}; if(token) headers.Authorization='Bearer '+token; await fetch('/api/profile',{method:'PUT',headers,body:JSON.stringify(profile)}) ; setEditing(false) }

  if(!profile) return <div className="card">Загрузка...</div>
  return (
    <div className="card">
      <div style={{display:'flex',justifyContent:'space-between'}}><div><div style={{fontWeight:700}}>{profile.FullName||'—'}</div><div className="small">{profile.Email||'—'}</div></div><div className="small">Статус: {profile.Verified? 'Подтверждён':'Не подтверждён'}</div></div>
      {editing? <>
        <div className="form-row"><input className="input" value={profile.FullName||''} onChange={e=>setProfile({...profile,FullName:e.target.value})} /></div>
        <div className="row"><button className="btn" onClick={save}>Сохранить</button><button className="btn-ghost" onClick={()=>setEditing(false)}>Отмена</button></div>
      </>: <div style={{marginTop:12}}><button className="btn" onClick={()=>setEditing(true)}>Редактировать</button></div>}
    </div>
  )
}
