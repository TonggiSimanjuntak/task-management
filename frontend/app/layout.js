import "./globals.css";

export const metadata = {
  title: "Task Management",
  description: "Simple Task Management App",
};

export default function RootLayout({ children }) {
  return (
    <html lang="id">
      <body>{children}</body>
    </html>
  );
}