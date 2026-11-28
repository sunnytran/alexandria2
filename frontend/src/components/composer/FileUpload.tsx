export function FileUpload({ fileName, onChange }: { fileName?: string; onChange?: (file?: File) => void }) {
  return <><label className="fileButton">Choose File<input type="file" onChange={(event) => onChange?.(event.target.files?.[0])} /></label><span className="fileStatus">{fileName ?? "No file chosen"}</span></>;
}
