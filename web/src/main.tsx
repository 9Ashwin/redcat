import { StrictMode } from "react"
import { createRoot } from "react-dom/client"
import { ToastProvider } from "@redcat/ui"
import App from "./App"
import "./main.css"

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <ToastProvider>
      <App />
    </ToastProvider>
  </StrictMode>,
)
