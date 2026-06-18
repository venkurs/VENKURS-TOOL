import React from "react";
import ReactDOM from "react-dom/client";

function App() {
  return (
    <div style={{ fontFamily: "system-ui", padding: 24, background: "#0f172a", color: "#e2e8f0", minHeight: "100vh" }}>
      <h1>OSINT Dominion ARES Mobile</h1>
      <p>Offline-first · DuckDB sync · Tauri shell</p>
    </div>
  );
}

ReactDOM.createRoot(document.getElementById("root")!).render(<App />);
