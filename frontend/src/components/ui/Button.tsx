export function Button({ children, type = "button", className = "" }: { children: React.ReactNode; type?: "button" | "submit" | "reset"; className?: string }) {
  return <button type={type} className={`button ${className}`}>{children}</button>;
}
