export type TabDefinition = { id: string; label: string };

export function Tabs({ active, onChange, tabs = [{ id: "all threads", label: "All Threads" }, { id: "popular", label: "Popular" }, { id: "recent", label: "Recent" }] }: { active: string; onChange: (tab: string) => void; tabs?: TabDefinition[] }) {
  return <div className="tabs">{tabs.map((tab) => <button type="button" key={tab.id} className={`tab ${active === tab.id ? "active" : ""}`} onClick={() => onChange(tab.id)}>{tab.label}</button>)}</div>;
}
