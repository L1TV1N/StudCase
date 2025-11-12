import React from 'react';
export default function RequestCard({r, onApprove, onReject}) {
  return (<div className='req-card'>
    <div className='req-top'><strong>{r.type}</strong> <span className='muted'>#{r.id}</span> <span className={'status '+r.status}>{r.status}</span></div>
    <div className='muted small'>{new Date(r.created_at).toLocaleString()}</div>
    <div style={{marginTop:8}}>{r.text}</div>
    {r.admin_comment && <div className='admin-comment'>Комментарий: {r.admin_comment}</div>}
    <div style={{marginTop:8}}>
      {onApprove && <button className='btn' onClick={()=>onApprove(r.id)}>Approve</button>}
      {onReject && <button className='btn-ghost' onClick={()=>onReject(r.id)} style={{marginLeft:8}}>Reject</button>}
    </div>
  </div>);
}