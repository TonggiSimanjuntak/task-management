// Teks yang tampil untuk setiap status
const statusLabel = {
  todo: "Todo",
  in_progress: "In Progress",
  done: "Done",
};

// Satu kartu task: judul, deskripsi, deadline, assignee, status, dan tombol aksi
export default function TaskCard({ task, onStatusChange, onEdit, onDelete }) {
  return (
    <div className="card task-item">
      <h3>{task.title}</h3>
      {task.description && <p>{task.description}</p>}
      <p className="task-meta">
        Deadline: {task.deadline} · Assignee: {task.assignee_name}
      </p>

      <div className="task-footer">
        <span className={"status status-" + task.status}>
          {statusLabel[task.status]}
        </span>

        <div className="task-actions">
          <select
            value={task.status}
            onChange={(e) => onStatusChange(task.id, e.target.value)}
          >
            <option value="todo">Todo</option>
            <option value="in_progress">In Progress</option>
            <option value="done">Done</option>
          </select>

          <button className="btn-secondary" onClick={() => onEdit(task)}>
            Ubah
          </button>

          <button className="btn-danger" onClick={() => onDelete(task.id)}>
            Hapus
          </button>
        </div>
      </div>
    </div>
  );
}