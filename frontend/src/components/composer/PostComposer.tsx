import { useState } from "react";

export function PostComposer({ open = true, onClose, onSubmit }: { open?: boolean; onClose?: () => void; onSubmit?: (text: string, file?: File) => void }) {
  const [text, setText] = useState("");
  const [file, setFile] = useState<File>();
  if (!open) return null;
  return (
    <form className="composer" onSubmit={(event) => { event.preventDefault(); onSubmit?.(text, file); setText(""); setFile(undefined); onClose?.(); }}>
      <div className="composerHeader"><strong>Create Post</strong>{onClose && <button className="composerClose" type="button" aria-label="Close composer" onClick={onClose}>×</button>}</div>
      <textarea placeholder="Post text..." value={text} onChange={(event) => setText(event.target.value)} />
      <div className="composerFooter"><label className="fileButton">Choose File<input type="file" onChange={(event) => setFile(event.target.files?.[0])} /></label><span className="fileStatus">{file?.name ?? "No file chosen"}</span><div><button className="button" type="submit">Post</button></div></div>
    </form>
  );
}
