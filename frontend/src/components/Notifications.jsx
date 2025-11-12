import React, { useEffect, useState } from 'react';
export default function Notifications(){
  const [toasts,setToasts]=useState([]);
  useEffect(()=>{
    const evt = new EventSource('/api/stream?user_id=demo_student');
    evt.onmessage = e=>{
      if(e.data==='connected') return;
      setToasts(p=>[e.data,...p].slice(0,6));
    };
    return ()=>evt.close();
  },[]);
  return (<div style={{position:'fixed',right:16,top:72,zIndex:999}}>
    {toasts.map((t,i)=>(<div key={i} className='toast'>{t}</div>))}
  </div>);
}