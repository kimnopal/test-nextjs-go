export interface Menu {
  id: string;
  name: string;
  parent_id: string | null;
  depth: number;
  order_index: number;
  created_at: string;
  updated_at: string;
  children?: Menu[];
}

export interface CreateMenuRequest {
  name: string;
  parent_id: string | null;
}

export interface UpdateMenuRequest {
  name: string;
  parent_id: string | null;
}

export interface MoveMenuRequest {
  new_parent_id: string | null;
}

export interface ReorderMenuRequest {
  new_order_index: number;
}

export interface ApiResponse<T> {
  message: string;
  data: T;
}

export interface ApiError {
  error: string;
  message: string;
  details?: string;
}

