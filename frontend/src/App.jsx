import { useEffect, useState } from 'react';

const initialToken = sessionStorage.getItem('nusapanel-token') || '';

export default function App() {
  const [token, setToken] = useState(initialToken);
  const [files, setFiles] = useState([]);
  const [status, setStatus] = useState('');
  const [database, setDatabase] = useState('');
  const [credentials, setCredentials] = useState(null);
  const [busy, setBusy] = useState(false);

  async function request(url, options = {}) {
    const response = await fetch(url, { ...options, headers: { ...(options.headers || {}), Authorization: `Bearer ${token}` } });
    const data = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(data.error || `Permintaan gagal (${response.status})`);
    return data;
  }

  async function refreshFiles() {
    try { setFiles(await request('/api/files')); }
    catch (error) { setStatus(error.message); }
  }

  useEffect(() => { if (token) refreshFiles(); }, [token]);

  function saveToken(event) {
    event.preventDefault();
    sessionStorage.setItem('nusapanel-token', token.trim());
    setToken(token.trim());
    setStatus('Token tersimpan untuk sesi browser ini.');
  }

  async function upload(event) {
    event.preventDefault();
    const selected = event.target.elements.file.files[0];
    if (!selected) return;
    setBusy(true); setStatus('Mengunggah file…');
    try {
      const form = new FormData(); form.append('file', selected);
      const result = await request('/api/files', { method: 'POST', body: form });
      setStatus(`File berhasil disimpan sebagai ${result.name}`);
      event.target.reset(); await refreshFiles();
    } catch (error) { setStatus(error.message); }
    finally { setBusy(false); }
  }

  async function createDatabase(event) {
    event.preventDefault(); setBusy(true); setCredentials(null); setStatus('Membuat database…');
    try {
      const result = await request('/api/databases', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ name: database.trim() }) });
      setCredentials(result); setStatus('Database berhasil dibuat. Simpan password sekarang; password hanya ditampilkan sekali.'); setDatabase('');
    } catch (error) { setStatus(error.message); }
    finally { setBusy(false); }
  }

  function logout() { sessionStorage.removeItem('nusapanel-token'); setToken(''); setFiles([]); setCredentials(null); setStatus(''); }

  return <main className="shell">
    <header className="topbar"><a className="brand" href="#home"><span className="brand-mark">N</span><span>Nusa<span className="brand-light">Panel</span><small>LINUX HOSTING CONTROL</small></span></a><span className="system-pill"><i /> API panel</span></header>
    <section className="intro" id="home"><div className="eyebrow">PANEL KONTROL SERVER</div><h1>Hosting Anda,<br/><em>dalam kendali.</em></h1><p>Kelola file dan database server dari satu tempat. Panel awal ini menyimpan unggahan secara privat dan membuat database PostgreSQL.</p></section>
    <section className="access card"><div><div className="eyebrow">AKSES ADMIN</div><h2>Koneksi panel</h2><p>Masukkan token API yang disetel di server. Token disimpan hanya pada sesi browser ini.</p></div><form onSubmit={saveToken} className="token-form"><label htmlFor="token">Token API</label><div className="inline-form"><input id="token" type="password" autoComplete="off" value={token} onChange={e => setToken(e.target.value)} placeholder="Token dari konfigurasi server" required minLength="32"/><button className="button secondary">Simpan token</button></div></form></section>
    {token && <div className="toolbar"><span><b className="dot"/> Terhubung menggunakan token sesi</span><button className="text-button" onClick={logout}>Keluar</button></div>}
    <div className="grid">
      <section className="card"><div className="section-heading"><div><div className="eyebrow">PENYIMPANAN</div><h2>Manajer file</h2></div><span className="count">{files.length} file</span></div><p>Unggah file ke penyimpanan privat. File diunduh sebagai attachment dan tidak dieksekusi.</p><form onSubmit={upload} className="upload-box"><label className="file-picker"><span className="upload-icon">↑</span><span>Pilih file untuk diunggah<small>Maksimum 25 MiB per file</small></span><input type="file" name="file" required/></label><button className="button" disabled={!token || busy}>Unggah file</button></form><div className="file-list">{files.length === 0 ? <div className="empty">Belum ada file atau token belum terhubung.</div> : files.map(file => <div className="file-row" key={file.name}><span className="file-icon">▤</span><span className="file-name">{file.name}<small>{formatSize(file.size)}</small></span><a className="download" href={`/api/files/${encodeURIComponent(file.name)}`} onClick={async e => { e.preventDefault(); try { const response = await fetch(e.currentTarget.href, { headers: { Authorization: `Bearer ${token}` } }); if (!response.ok) throw new Error('Unduhan gagal'); const blob = await response.blob(); const link = document.createElement('a'); link.href = URL.createObjectURL(blob); link.download = file.name; link.click(); URL.revokeObjectURL(link.href); } catch (error) { setStatus(error.message); } }}>Unduh ↓</a></div>)}</div></section>
      <section className="card"><div className="eyebrow">POSTGRESQL</div><h2>Buat database</h2><p>Buat database dan role login khusus dengan password acak. Kredensial hanya tampil sekali.</p><form onSubmit={createDatabase} className="db-form"><label htmlFor="db-name">Nama database</label><input id="db-name" value={database} onChange={e => setDatabase(e.target.value)} placeholder="contoh: website_db" pattern="[a-z][a-z0-9_]{2,39}" title="3–40 karakter: huruf kecil, angka, underscore; awali huruf" required/><small>3–40 karakter, huruf kecil, angka, underscore; awali huruf.</small><button className="button" disabled={!token || busy}>＋ Buat database</button></form>{credentials && <div className="credentials"><strong>Database siap — simpan sekarang</strong><div>Database: <code>{credentials.database}</code></div><div>Pengguna: <code>{credentials.username}</code></div><div>Password: <code>{credentials.password}</code></div></div>}</section>
    </div>
    {status && <div className="notice" role="status">{status}</div>}
    <footer><span>NusaPanel <span className="brand-light">· Fondasi panel hosting</span></span><span>Gunakan HTTPS dan firewall sebelum akses publik.</span></footer>
  </main>;
}

function formatSize(bytes) { if (bytes < 1024) return `${bytes} B`; if (bytes < 1048576) return `${(bytes / 1024).toFixed(1)} KB`; return `${(bytes / 1048576).toFixed(1)} MB`; }
