export function getAuthHeaders(){ const t = (localStorage.getItem('token')||'').replace(/[^\x00-\x7F]/g,''); return t?{Authorization:'Bearer '+t}:{}} 
export async function jsonPost(url, body){ return fetch(url,{method:'POST',headers:{'Content-Type':'application/json', ...getAuthHeaders()}, body: JSON.stringify(body)}) }
export async function jsonGet(url){ return fetch(url,{headers:{...getAuthHeaders()}}) }
