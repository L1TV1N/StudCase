self.addEventListener('install', e=>{ self.skipWaiting(); })
self.addEventListener('activate', e=>{ clients.claim(); })
self.addEventListener('push', e=>{ const data = e.data? e.data.text() : 'Новое уведомление'; self.registration.showNotification('StudCase', {body:data}); });
