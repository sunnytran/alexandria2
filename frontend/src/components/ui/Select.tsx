export function Select({ options, value, onChange }: { options: string[]; value?: string; onChange?: (value: string) => void }) {
  return <select value={value} onChange={(event) => onChange?.(event.target.value)}>{options.map((option) => <option key={option}>{option}</option>)}</select>;
}
