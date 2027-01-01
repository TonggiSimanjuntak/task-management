// Form tambah / ubah task
export default function TaskForm({ form, users, editId, formError, onChange, onSubmit, onCancel, errorCount }) {
  const today = new Date().toLocaleDateString("en-CA");
  const minDate = editId ? undefined : today;

  return (
    <form className="card task-form" onSubmit={onSubmit}>
      <div className="task-form-header">
        <h2>{editId ? "Ubah Task" : "Tambah Task"}</h2>
        <button type="button" className="btn-close" onClick={onCancel} title="Tutup form">
          ×
        </button>
      </div>

      {formError && (
        <p key={errorCount} className="error shake">
          {formError}
        </p>
      )}

      <div className="form-group">
        <label>Judul</label>
        <input type="text" name="title" value={form.title} onChange={onChange} />
      </div>

      <div className="form-group">
        <label>Deskripsi</label>
        <textarea name="description" rows="3" value={form.description} onChange={onChange} />
      </div>

      <div className="form-row">
        <div className="form-group">
          <label>Status</label>
          <select name="status" value={form.status} onChange={onChange}>
            <option value="todo">Todo</option>
            <option value="in_progress">In Progress</option>
            <option value="done">Done</option>
          </select>
        </div>

        <div className="form-group">
          <label>Deadline</label>
          <input
            type="date"
            name="deadline"
            value={form.deadline}
            onChange={onChange}
            min={minDate}
          />
        </div>
      </div>

      <div className="form-group">
        <label>Assignee</label>
        <select name="assignee_id" value={form.assignee_id} onChange={onChange}>
          <option value="">-- Pilih assignee --</option>
          {users.map((u) => (
            <option key={u.id} value={u.id}>
              {u.name}
            </option>
          ))}
        </select>
      </div>

      <div className="form-actions">
        <button type="button" className="btn-secondary" onClick={onCancel}>
          Batal
        </button>
        <button type="submit">Simpan</button>
      </div>
    </form>
  );
}