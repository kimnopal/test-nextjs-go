import axios, { AxiosError } from "axios";
import {
  Menu,
  CreateMenuRequest,
  UpdateMenuRequest,
  MoveMenuRequest,
  ReorderMenuRequest,
  ApiResponse,
  ApiError,
} from "@/types/menu";

const API_BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:3000";

const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    "Content-Type": "application/json",
  },
});

// Error handler
const handleApiError = (error: AxiosError<ApiError>): never => {
  if (error.response) {
    throw {
      error: error.response.data.error,
      message: error.response.data.message,
      details: error.response.data.details,
    };
  }
  throw {
    error: "Network Error",
    message: "Failed to connect to the server",
  };
};

// API Methods
export const menuApi = {
  // Get all menus in hierarchical structure
  getAllMenus: async (): Promise<Menu[]> => {
    try {
      const response = await apiClient.get<ApiResponse<Menu[]>>("/api/menus");
      return response.data.data;
    } catch (error) {
      return handleApiError(error as AxiosError<ApiError>);
    }
  },

  // Get menu by ID
  getMenuById: async (id: string): Promise<Menu> => {
    try {
      const response = await apiClient.get<ApiResponse<Menu>>(
        `/api/menus/${id}`
      );
      return response.data.data;
    } catch (error) {
      return handleApiError(error as AxiosError<ApiError>);
    }
  },

  // Create new menu
  createMenu: async (data: CreateMenuRequest): Promise<Menu> => {
    try {
      const response = await apiClient.post<ApiResponse<Menu>>(
        "/api/menus",
        data
      );
      return response.data.data;
    } catch (error) {
      return handleApiError(error as AxiosError<ApiError>);
    }
  },

  // Update menu
  updateMenu: async (id: string, data: UpdateMenuRequest): Promise<Menu> => {
    try {
      const response = await apiClient.put<ApiResponse<Menu>>(
        `/api/menus/${id}`,
        data
      );
      return response.data.data;
    } catch (error) {
      return handleApiError(error as AxiosError<ApiError>);
    }
  },

  // Delete menu
  deleteMenu: async (id: string): Promise<void> => {
    try {
      await apiClient.delete(`/api/menus/${id}`);
    } catch (error) {
      return handleApiError(error as AxiosError<ApiError>);
    }
  },

  // Move menu to different parent (bonus feature)
  moveMenu: async (id: string, data: MoveMenuRequest): Promise<void> => {
    try {
      await apiClient.patch(`/api/menus/${id}/move`, data);
    } catch (error) {
      return handleApiError(error as AxiosError<ApiError>);
    }
  },

  // Reorder menu (bonus feature)
  reorderMenu: async (id: string, data: ReorderMenuRequest): Promise<void> => {
    try {
      await apiClient.patch(`/api/menus/${id}/reorder`, data);
    } catch (error) {
      return handleApiError(error as AxiosError<ApiError>);
    }
  },
};
