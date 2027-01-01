"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { apiFetch } from "@/lib/api";
import LoginForm from "@/components/LoginForm";

export default function LoginPage() {
  const router = useRouter();

  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  // Kirim username dan password ke backend
  async function handleSubmit(e) {
    e.preventDefault();
    setError("");
    setLoading(true);

    const res = await apiFetch("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ username: username, password: password }),
    });

    setLoading(false);

    if (!res.success) {
      setError(res.message);
      return;
    }

    localStorage.setItem("token", res.data.token);
    router.push("/tasks");
  }

  return (
    <main className="login-page">
      <LoginForm
        username={username}
        password={password}
        error={error}
        loading={loading}
        onUsernameChange={setUsername}
        onPasswordChange={setPassword}
        onSubmit={handleSubmit}
      />
    </main>
  );
}