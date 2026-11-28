export type ImageAsset = {
  src: string;
  sourceWidth?: number;
  sourceHeight?: number;
  crop?: { x: number; y: number };
  alt?: string;
};

export type Thread = {
  id: string;
  board: string;
  title: string;
  description?: string;
  image?: ImageAsset;
  replies: number;
  images: number;
  timestamp: string;
};
