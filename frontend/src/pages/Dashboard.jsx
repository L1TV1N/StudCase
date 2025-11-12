import React, { useEffect, useState } from 'react';
import API from '../utils/http';
import RequestCard from '../components/RequestCard';

export default function Dashboard() {
  const [type, setType] = useState('Справка');
  const [text, setText] = useState('');
  const [reqs, setReqs] = useState([]);
  const [templates, setTemplates] = useState([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    load();
    loadTemplates();
  }, []);

  async function load() {
    setLoading(true);
    try {
      const r = await API.get('/api/requests');
      setReqs(r.data || []);
    } catch (e) {
      console.error(e);
      alert('Не удалось загрузить заявки');
    } finally {
      setLoading(false);
    }
  }

  async function loadTemplates() {
    try {
      const r = await API.get('/api/templates');
      setTemplates(r.data || []);
    } catch (e) {
      console.error(e);
    }
  }

  async function submit(e) {
    e.preventDefault();
    if (!text.trim()) {
      alert('Введите текст заявки');
      return;
    }
    try {
      await API.post('/api/requests', { type, text });
      setText('');
      await load();
      alert('Заявка отправлена');
    } catch (err) {
      console.error(err);
      alert('Ошибка при отправке');
    }
  }

  return (
    <div style={{ display: 'flex', gap: 20 }}>
      <div style={{ flex: 1 }}>
        <div className="card">
          <h2>Подать заявку</h2>
          <div style={{ marginBottom: 10 }}>
            {templates.map((t) => (
              <button
                key={t.id}
                className="btn-ghost"
                onClick={() => {
                  setType(t.name.includes('Академ') ? 'Академотпуск' : (t.name.includes('общежит') ? 'Общежитие' : 'Справка'));
                  setText(t.text);
                }}
                style={{ marginRight: 8, marginBottom: 6 }}
              >
                {t.name}
              </button>
            ))}
          </div>

          <form onSubmit={submit}>
            <label className="small">Тип</label>
            <select className="input" value={type} onChange={(e) => setType(e.target.value)}>
              <option>Справка</option>
              <option>Академотпуск</option>
              <option>Общежитие</option>
              <option>Другое</option>
            </select>

            <label className="small" style={{ marginTop: 8 }}>Текст</label>
            <textarea className="input" rows={6} value={text} onChange={(e) => setText(e.target.value)} />

            <div style={{ marginTop: 10 }}>
              <button className="btn" type="submit">Отправить</button>
              <button className="btn-ghost" type="button" style={{ marginLeft: 8 }} onClick={() => { setText(''); }}>Очистить</button>
            </div>
          </form>
        </div>

        <div className="card">
          <h2>Мои заявки</h2>
          {loading && <div className="small">Загрузка...</div>}
          {!loading && reqs.length === 0 && <div className="small">Заявок нет</div>}
          {!loading && reqs.map((r) => <RequestCard key={r.id} r={r} />)}
        </div>
      </div>

      <aside style={{ width: 360 }}>
        <div className="card">
          <h3>Уведомления</h3>
          <div className="small">Live-уведомления — появятся в правом верхнем углу экрана</div>
        </div>

        <div className="card">
          <h3>Шаблоны</h3>
          <div className="small">Используй быстрые шаблоны выше для ускорения подачи заявки.</div>
        </div>
      </aside>
    </div>
  );
}
