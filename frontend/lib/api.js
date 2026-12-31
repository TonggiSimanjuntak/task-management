const API_URL = process.env.NEXT_PUBLIC_API_URL;

// apiFetch memanggil API backend dan otomatis menempelkan token.
export async function apiFetch(path, options = {}) {
  const token = localStorage.getItem("token");

  const headers = { "Content-Type": "application/json" };
  if (token) {
    headers.Authorization = "Bearer " + token;
  }

  try {
    const res = await fetch(API_URL + path, { ...options, headers });
    const json = await res.json();

    // Token tidak valid atau kedaluwarsa → hapus token, kembali ke login
    if (res.status === 401 && path !== "/api/auth/login") {
      localStorage.removeItem("token");
      window.location.href = "/login";
    }

    return json;
  } catch {
    return { success: false, message: "Tidak dapat terhubung ke server", data: null };
  }
}