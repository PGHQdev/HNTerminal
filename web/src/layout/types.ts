export type Story = {
  id: number;
  title: string;
  url?: string;
  score: number;
  descendants: number;
  by: string;
  time: number;
  type: string;
  velocity: number;
  heat: number;
  controversy: number;
  tags?: string[];
  cluster_size?: number;
  percentile?: number;
};
