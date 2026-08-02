export type SearchHit = {
  id: number;
  title: string;
  url?: string;
  points: number;
  num_comments: number;
  created_at_i: number;
  author: string;
};

export type SearchResponse = {
  hits: SearchHit[];
  page: number;
  nbPages: number;
};
