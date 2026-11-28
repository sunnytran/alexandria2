import type { CSSProperties } from "react";
import type { ImageAsset } from "../../types/thread";

export function Image({ asset, className = "", size, alt = "" }: { asset: ImageAsset; className?: string; size?: number; alt?: string }) {
  const crop = asset.crop;
  const style: CSSProperties = crop ? {
    backgroundImage: `url(${asset.src})`,
    backgroundSize: `${asset.sourceWidth ?? 1448}px ${asset.sourceHeight ?? 1086}px`,
    backgroundPosition: `-${crop.x}px -${crop.y}px`,
  } : { backgroundImage: `url(${asset.src})` };
  if (size) { style.width = size; style.height = size; }
  return <span className={`image ${className}`} role="img" aria-label={alt || asset.alt || ""} style={style} />;
}
