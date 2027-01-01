"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { apiFetch } from "@/lib/api";
import TaskCard from "@/components/TaskCard";
import TaskForm from "@/components/TaskForm";

// Teks yang tampil untuk setiap status
const statusLabel = {
  todo: "Todo",
  in_progress: "In Progress",
  done: "Done",
};

// Isi awal form (kosong)
const emptyForm = {
  title: "",
  description: "",
  status: "todo",
  deadline: "",
  assignee_id: "",
};

export default function TasksPage() {
  const router = useRouter();

  // Data halaman
  const [user, setUser] = useState(null);
  const [tasks, setTasks] = useState([]);
  const [users, setUsers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  // Data form tambah / ubah
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState(emptyForm);
  const [formError, setFormError] = useState("");
  const [editId, setEditId] = useState(null); // null = tambah, berisi id = ubah

  // Keluar: hapus token lalu ke halaman login
  function handleLogout() {
    localStorage.removeItem("token");
    router.replace("/login");
  }

  // Ambil ulang daftar task setelah ada perubahan
  async function loadTasks() {
    const res = await apiFetch("/api/tasks");
    if (res.success) {
      setTasks(res.data);
    } else {
      setError(res.message);
    }
  }

  // Ubah status task dari dropdown di kartu
  async function handleStatusChange(id, status) {
    const res = await apiFetch("/api/tasks/" + id + "/status", {
      method: "PATCH",
      body: JSON.stringify({ status: status }),
    });

    if (res.success) {
      setError("");
      loadTasks();
    } else {
      setError(res.message);
    }
  }

  // Hapus task setelah dikonfirmasi
  async function handleDelete(id) {
    if (!confirm("Yakin ingin menghapus task ini?")) {
      return;
    }

    const res = await apiFetch("/api/tasks/" + id, {
      method: "DELETE",
    });

    if (res.success) {
      setError("");
      loadTasks();
    } else {
      setError(res.message);
    }
  }

  // Catat isian input ke form
  function handleChange(e) {
    setForm({ ...form, [e.target.name]: e.target.value });
  }

  // Buka form untuk mengubah task
  function handleEdit(task) {
    setForm({
      title: task.title,
      description: task.description,
      status: task.status,
      deadline: task.deadline,
      assignee_id: task.assignee_id,
    });
    setEditId(task.id);
    setFormError("");
    setShowForm(true);
  }

  // Tutup dan kosongkan form
  function closeForm() {
    setShowForm(false);
    setForm(emptyForm);
    setFormError("");
    setEditId(null);
  }

  // Simpan form: tambah (POST) atau ubah (PUT)
  async function handleSubmit(e) {
    e.preventDefault();

    const body = JSON.stringify({ ...form, assignee_id: Number(form.assignee_id) });

    let res;
    if (editId) {
      res = await apiFetch("/api/tasks/" + editId, { method: "PUT", body: body });
    } else {
      res = await apiFetch("/api/tasks", { method: "POST", body: body });
    }

    if (res.success) {
      closeForm();
      loadTasks();
    } else {
      setFormError(res.message);
    }
  }

  // Saat halaman dibuka: cek login, lalu ambil data
  useEffect(() => {
    const token = localStorage.getItem("token");
    if (!token) {
      router.replace("/login");
      return;
    }

    apiFetch("/api/auth/me").then((res) => {
      if (res.success) {
        setUser(res.data);
      }
    });

    apiFetch("/api/tasks").then((res) => {
      if (res.success) {
        setTasks(res.data);
      } else {
        setError(res.message);
      }
      setLoading(false);
    });

    apiFetch("/api/users").then((res) => {
      if (res.success) {
        setUsers(res.data);
      }
    });
  }, []);

  return (
    <main className="tasks-page">
      <header className="tasks-header">
        <h1>Daftar Task</h1>
        <div className="tasks-user">
          <span>Halo, {user ? user.name : "..."}</span>
          <button onClick={handleLogout}>Keluar</button>
        </div>
      </header>


    {/* Tombol tambah, tampil kalau form tertutup */}
      {!showForm && (
        <div className="tasks-toolbar">
          <button onClick={() => setShowForm(true)}>+ Tambah Task</button>
        </div>
      )}

    {/* Form tambah / ubah, tampil kalau form dibuka */}
      {showForm && (
        <TaskForm
          form={form}
          users={users}
          editId={editId}
          formError={formError}
          onChange={handleChange}
          onSubmit={handleSubmit}
          onCancel={closeForm}
        />
      )}


      {/* Keadaan halaman */}
      {loading && <p>Memuat...</p>}
      {error && <p className="error">{error}</p>}
      {!loading && !error && tasks.length === 0 && <p>Belum ada task.</p>}


      {/* Daftar task */}
      <div className="task-list">
        {tasks.map((task) => (
          <TaskCard
            key={task.id}
            task={task}
            onStatusChange={handleStatusChange}
            onEdit={handleEdit}
            onDelete={handleDelete}
          />
        ))}
      </div>
    </main>
  );
}