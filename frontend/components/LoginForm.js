// Form login: username, password, pesan error, dan tombol masuk
export default function LoginForm({
  username,
  password,
  error,
  loading,
  onUsernameChange,
  onPasswordChange,
  onSubmit,
}) {
  return (
    <form className="card login-card" onSubmit={onSubmit}>
      <h1>Login</h1>

      {error && <p className="error">{error}</p>}

      <div className="form-group">
        <label>Username</label>
        <input
          type="text"
          value={username}
          onChange={(e) => onUsernameChange(e.target.value)}
        />
      </div>

      <div className="form-group">
        <label>Password</label>
        <input
          type="password"
          value={password}
          onChange={(e) => onPasswordChange(e.target.value)}
        />
      </div>

      <button type="submit" className="btn-full" disabled={loading}>
        {loading ? "Memproses..." : "Masuk"}
      </button>

      <p className="hint">Akun demo: tonggi / password123</p>
    </form>
  );
}