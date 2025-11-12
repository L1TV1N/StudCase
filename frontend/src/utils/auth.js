import jwtDecode from 'jwt-decode';
export function saveToken(t){localStorage.setItem('token',t)}
export function getToken(){return localStorage.getItem('token')}
export function logout(){localStorage.removeItem('token')}
export function getRole(){try{const t=getToken(); if(!t) return null; const d=jwtDecode(t); return d.role;}catch(e){return null}}