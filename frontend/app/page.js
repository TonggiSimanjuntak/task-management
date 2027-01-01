import { redirect } from "next/navigation";

export default function Home() {
  redirect("/tasks"); // diubah dari login agar jika masih ada token dia lagnsug diarahkan ke halaman tasks
}