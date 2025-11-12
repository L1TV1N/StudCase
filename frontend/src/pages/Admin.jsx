import React, { useEffect, useState } from 'react';
import API from '../utils/http';
import RequestCard from '../components/RequestCard';

export default function Admin() {
  const [reqs, setReqs] = useState([]);
  const [status, setStatus] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    load();
  }, []);

  async function load() {
    setLoading(true);
    try {
      const r = await API.get('/api/admin/requests', { params: { status } });
      setReqs(r.data || []);
    } catch (e) {
      console.error(e);
      alert('Ошибка при загрузке заявок');
    } finally {
      setLoading(false);
    }
  }

  async function approve(id) {
    if (!confirm(`Подтвердить заявку #${id}?`)) return;
    try {
      await API.post(`/api/admin/requests/${id}/approve`, { admin_comment: 'Одобрено' });
      await load();
    } catch (e) {
      console.error(e);
      alert('Ошибка при одобрении');
    }
  }

  async function reject(id) {
    const reason = prompt('Причина отклонения (опционально):') || 'Отклонено';
    try {
      await API.post(`/api/admin/requests/${id}/reject`, { admin_comment: reason });
      await load();
    } catch (e) {
      console.error(e);
      alert('Ошибка при отклонении');
    }
  }

  async function exportCSV() {
    try {
      window.open('/api/admin/export', '_blank');
    } catch (e) {
      console.error(e);
      alert('Ошибка при экспорте');
    }
  }

  return (
    <div>
      <div className="card" style={{ marginBottom: 18 }}>
        <h2>Admin panel</h2>
        <div style={{ display: 'flex', gap: 12, alignItems: 'center' }}>
          <label className="small">Фильтр по статусу</label>
          <select className="input" value={status} onChange={(e) => setStatus(e.target.value)} style={{ maxWidth: 220 }}>
            <option value="">Все</option>
            <option value="pending">pending</option>
            <option value="approved">approved</option>
            <option value="rejected">rejected</option>
          </select>
          <div>
            <button className="btn" onClick={load} style={{ marginLeft: 8 }}>Apply</button>
            <button className="btn-ghost" onClick={exportCSV} style={{ marginLeft: 8 }}>Export CSV</button>
          </div>
        </div>
      </div>

      <div className="card">
        <h3>Requests</h3>
        {loading && <div className="small">Loading...</div>}
        {!loading && reqs.length === 0 && <div className="small">Заявок нет</div>}
        {!loading && reqs.map((r) => (
          <RequestCard key={r.id} r={r} onApprove={approve} onReject={reject} />
        ))}
      </div>
    </div>
  );
}
