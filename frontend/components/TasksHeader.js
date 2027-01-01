// Bagian atas halaman tasks: judul, nama user, tombol keluar, dan tombol tambah
export default function TasksHeader({ userName, showAddButton, onLogout, onAdd }) {
  return (
    <div className="tasks-top">
      <header className="tasks-header">
        <h1>Daftar Task</h1>
        <div className="tasks-user">
          <span>Halo, {userName}</span>
          <button onClick={onLogout}>Keluar</button>
        </div>
      </header>

      {showAddButton && (
        <div className="tasks-toolbar">
          <button onClick={onAdd}>+ Tambah Task</button>
        </div>
      )}
    </div>
  );
}