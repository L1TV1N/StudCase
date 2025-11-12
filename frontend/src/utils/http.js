import axios from 'axios';
const API=axios.create({baseURL:import.meta.env.VITE_API_BASE||'http://localhost:3000'});
API.interceptors.request.use(cfg=>{const t=localStorage.getItem('token'); if(t) cfg.headers.Authorization='Bearer '+t; return cfg});
export default API;