import { useEffect, useState } from 'react';

export default function App() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [csrf, setCsrf] = useState('');
  const [role, setRole] = useState('');
  const [files, setFiles] = useState([]);
  const [database, setDatabase] = useState('');
  const [credentials, setCredentials] = useState(null);
  const [status, setStatus] = useState('');
  const [busy, setBusy] = useState(false);

  async function request(url, options = {}) {
    const headers = { ...(options.headers || {}) };
    if (csrf) headers['X-CSRF-Token'] = csrf;
    const response = await fetch(url, { ...options, headers, credentials: 'same-origin' });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(data.error || `Permintaan gagal (${response.status})`);
    return data;
  }

  async function refreshFiles() {
    try { setFiles(await request('/api/files')); }
    catch (error) { setStatus(error.message); }
  }

  useEffect(() => { if (role) refreshFiles(); }, [role]);

  async function login(event) {
    event.preventDefault(); setBusy(true); setStatus('Masuk…');
    try {
      const result = await request('/api/auth/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ email, password }) });
      setRole(result.role); setCsrf(result.csrfToken); setPassword(''); setStatus(`Berhasil masuk sebagai ${result.role}.`);
    } catch (error) { setStatus(error.message); }
    finally { setBusy(false); }
  }

  async function logout() {
    try { await request('/api/auth/logout', { method: 'POST' }); } catch { /* clear local state even if the session expired */ }
    setRole(''); setCsrf(''); setFiles([]); setCredentials(null); setStatus('Sesi berakhir.');
  }

  async function upload(event) {
    event.preventDefault(); const selected = event.target.elements.file.files[0]; if (!selected) return;
    setBusy(true); setStatus('Mengunggah file…');
    try { const form = new FormData(); form.append('file', selected); const result = await request('/api/files', { method: 'POST', body: form }); setStatus(`File berhasil disimpan sebagai ${result.name}`); event.target.reset(); await refreshFiles(); }
    catch (error) { setStatus(error.message); } finally { setBusy(false); }
  }

  async function createDatabase(event) {
    event.preventDefault(); setBusy(true); setCredentials(null); setStatus('Membuat database…');
    try { const result = await request('/api/databases', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: database.trim() }) }); setCredentials(result); setStatus('Database dibuat. Simpan password sekarang; hanya ditampilkan sekali.'); setDatabase(''); }
    catch (error) { setStatus(error.message); } finally { setBusy(false); }
  }

  async function download(file) {
    try { const response = await request(`/api/files/${encodeURIComponent(file.name)}`); const blob = await response.blob(); const link = document.createElement('a'); link.href = URL.createObjectURL(blob); link.download = file.name; link.click(); URL.revokeObjectURL(link.href); }
    catch (error) { setStatus(error.message); }
  }

  return <main className="shell">
    <header className="topbar"><a className="brand" href="#home"><span className="brand-mark">N</span><span>Nusa<span className="brand-light">Panel</span><small>LINUX HOSTING CONTROL</small></span></a><span className="system-pill"><i /> API panel</span></header>
    <section className="intro" id="home"><div className="eyebrow">PANEL KONTROL SERVER</div><h1>Hosting Anda,<br/><em>dalam kendali.</em></h1><p>Kelola file dan database server dari satu tempat. Panel ini adalah fondasi awal, belum untuk hosting produksi.</p></section>
    {!role ? <section className="access card"><div><div className="eyebrow">AKUN PANEL</div><h2>Masuk ke NusaPanel</h2><p>Akun admin awal dibuat dari konfigurasi server. Hubungkan lewat HTTPS untuk akses jarak jauh.</p></div><form onSubmit={login} className="token-form"><label htmlFor="email">Email</label><input id="email" type="email" autoComplete="username" value={email} onChange={e => setEmail(e.target.value)} required/><label htmlFor="password">Kata sandi</label><div className="inline-form"><input id="password" type="password" autoComplete="current-password" value={password} onChange={e => setPassword(e.target.value)} required/><button className="button secondary" disabled={busy}>Masuk</button></div></form></section> : <>
      <div className="toolbar"><span><b className="dot"/> Masuk sebagai <strong>{role}</strong></span><button className="text-button" onClick={logout}>Keluar</button></div>
      <div className="grid"><section className="card"><div className="section-heading"><div><div className="eyebrow">PENYIMPANAN</div><h2>Manajer file</h2></div><span className="count">{files.length} file</span></div><p>Unggah file ke penyimpanan privat. File diunduh sebagai attachment dan tidak dieksekusi.</p><form onSubmit={upload} className="upload-box"><label className="file-picker"><span className="upload-icon">↑</span><span>Pilih file untuk diunggah<small>Maksimum 25 MiB per file</small></span><input type="file" name="file" required/></label><button className="button" disabled={busy}>Unggah file</button></form><div className="file-list">{files.length === 0 ? <div className="empty">Belum ada file.</div> : files.map(file => <div className="file-row" key={file.name}><span className="file-icon">▤</span><span className="file-name">{file.name}<small>{formatSize(file.size)}</small></span><button className="download" onClick={() => download(file)}>Unduh ↓</button></div>)}</div></section>
      <section className="card"><div className="eyebrow">POSTGRESQL</div><h2>Buat database</h2><p>Buat database dan role login khusus dengan password acak. Kredensial hanya tampil sekali.</p><form onSubmit={createDatabase} className="db-form"><label htmlFor="db-name">Nama database</label><input id="db-name" value={database} onChange={e => setDatabase(e.target.value)} placeholder="contoh: website_db" pattern="[a-z][a-z0-9_]{2,39}" required/><small>3–40 karakter, huruf kecil, angka, underscore; awali huruf.</small><button className="button" disabled={busy || role !== 'admin'}>＋ Buat database</button>{role !== 'admin' && <small>Perlu hak admin.</small>}</form>{credentials && <div className="credentials"><strong>Database siap — simpan sekarang</strong><div>Database: <code>{credentials.database}</code></div><div>Pengguna: <code>{credentials.username}</code></div><div>Password: <code>{credentials.password}</code></div></div>}</section></div>
    </>}
    {status && <div className="notice" role="status">{status}</div>}
    <footer><span>NusaPanel <span className="brand-light">· Fondasi panel hosting</span></span><span>Gunakan HTTPS dan firewall sebelum akses publik.</span></footer>
  </main>;
}
function formatSize(bytes) { if (bytes < 1024) return `${bytes} B`; if (bytes < 1048576) return `${(bytes / 1024).toFixed(1)} KB`; return `${(bytes / 1048576).toFixed(1)} MB`; }
