import React from 'react'

export default function Admin(){
  const [reqs,setReqs]=React.useState([])
  const [selected,setSelected]=React.useState([])
  React.useEffect(()=>{ fetch('/api/admin/requests').then(r=>r.ok?r.json():[]).then(setReqs).catch(()=>{}) },[])
  const toggle = id => setSelected(s=> s.includes(id)? s.filter(x=>x!==id): [...s,id])
  const bulk = async (action)=>{ if(selected.length===0) return alert('Выберите заявки'); const res = await fetch('/api/admin/requests/bulk',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({ids:selected,action})}); if(!res.ok) return alert('Ошибка'); alert('Готово'); }
  const exportCsv = ()=> window.open('/api/admin/export','_blank')
  return (
    <div>
      <div className="card"><div style={{fontWeight:700}}>Админ панель</div><div className="row"><button className="btn" onClick={()=>bulk('approve')}>Одобрить выбранные</button><button className="btn" style={{marginLeft:8}} onClick={()=>bulk('reject')}>Отклонить</button><button className="btn" style={{marginLeft:8}} onClick={exportCsv}>Export CSV</button></div></div>
      {reqs.map(r=>(
        <div key={r.ID} className="card" style={{marginTop:8}}>
          <div style={{display:'flex',alignItems:'center',justifyContent:'space-between'}}><div><input type="checkbox" checked={selected.includes(r.ID)} onChange={()=>toggle(r.ID)} /> <b>#{r.ID}</b> {r.Type}</div><div className="small">{r.Status}</div></div>
          <div style={{marginTop:8}}>{r.Text}</div>
        </div>
      ))}
    </div>
  )
}
