"use client";

import React, {
  createContext,
  useContext,
  useState,
  useCallback,
  ReactNode,
} from "react";
import { Menu, CreateMenuRequest, UpdateMenuRequest } from "@/types/menu";
import { menuApi } from "@/services/api";
import { toast } from "sonner";

interface MenuContextType {
  menus: Menu[];
  loading: boolean;
  selectedMenu: Menu | null;
  expandedMenus: Set<string>;
  searchQuery: string;
  setSearchQuery: (query: string) => void;
  fetchMenus: () => Promise<void>;
  createMenu: (data: CreateMenuRequest) => Promise<void>;
  updateMenu: (id: string, data: UpdateMenuRequest) => Promise<void>;
  deleteMenu: (id: string) => Promise<void>;
  selectMenu: (menu: Menu | null) => void;
  toggleExpand: (menuId: string) => void;
  expandAll: () => void;
  collapseAll: () => void;
  moveMenu: (id: string, newParentId: string | null) => Promise<void>;
  reorderMenu: (id: string, newOrderIndex: number) => Promise<void>;
}

const MenuContext = createContext<MenuContextType | undefined>(undefined);

export const useMenuContext = () => {
  const context = useContext(MenuContext);
  if (!context) {
    throw new Error("useMenuContext must be used within a MenuProvider");
  }
  return context;
};

interface MenuProviderProps {
  children: ReactNode;
}

export const MenuProvider: React.FC<MenuProviderProps> = ({ children }) => {
  const [menus, setMenus] = useState<Menu[]>([]);
  const [loading, setLoading] = useState(false);
  const [selectedMenu, setSelectedMenu] = useState<Menu | null>(null);
  const [expandedMenus, setExpandedMenus] = useState<Set<string>>(new Set());
  const [searchQuery, setSearchQuery] = useState("");

  const fetchMenus = useCallback(async () => {
    setLoading(true);
    try {
      const data = await menuApi.getAllMenus();
      setMenus(data);
    } catch (error: any) {
      toast.error(error.message || "Failed to fetch menus");
    } finally {
      setLoading(false);
    }
  }, []);

  const createMenu = useCallback(
    async (data: CreateMenuRequest) => {
      setLoading(true);
      try {
        await menuApi.createMenu(data);
        await fetchMenus();
        toast.success("Menu created successfully");
      } catch (error: any) {
        toast.error(error.message || "Failed to create menu");
        throw error;
      } finally {
        setLoading(false);
      }
    },
    [fetchMenus]
  );

  const updateMenu = useCallback(
    async (id: string, data: UpdateMenuRequest) => {
      setLoading(true);
      try {
        const updated = await menuApi.updateMenu(id, data);
        await fetchMenus();
        setSelectedMenu(updated);
        toast.success("Menu updated successfully");
      } catch (error: any) {
        toast.error(error.message || "Failed to update menu");
        throw error;
      } finally {
        setLoading(false);
      }
    },
    [fetchMenus]
  );

  const deleteMenu = useCallback(
    async (id: string) => {
      setLoading(true);
      try {
        await menuApi.deleteMenu(id);
        await fetchMenus();
        if (selectedMenu?.id === id) {
          setSelectedMenu(null);
        }
        toast.success("Menu deleted successfully");
      } catch (error: any) {
        toast.error(error.message || "Failed to delete menu");
        throw error;
      } finally {
        setLoading(false);
      }
    },
    [fetchMenus, selectedMenu]
  );

  const selectMenu = useCallback((menu: Menu | null) => {
    setSelectedMenu(menu);
  }, []);

  const toggleExpand = useCallback((menuId: string) => {
    setExpandedMenus((prev) => {
      const newSet = new Set(prev);
      if (newSet.has(menuId)) {
        newSet.delete(menuId);
      } else {
        newSet.add(menuId);
      }
      return newSet;
    });
  }, []);

  const getAllMenuIds = useCallback((menuList: Menu[]): string[] => {
    const ids: string[] = [];
    const traverse = (items: Menu[]) => {
      items.forEach((item) => {
        ids.push(item.id);
        if (item.children && item.children.length > 0) {
          traverse(item.children);
        }
      });
    };
    traverse(menuList);
    return ids;
  }, []);

  const expandAll = useCallback(() => {
    const allIds = getAllMenuIds(menus);
    setExpandedMenus(new Set(allIds));
  }, [menus, getAllMenuIds]);

  const collapseAll = useCallback(() => {
    setExpandedMenus(new Set());
  }, []);

  const moveMenu = useCallback(
    async (id: string, newParentId: string | null) => {
      setLoading(true);
      try {
        await menuApi.moveMenu(id, { new_parent_id: newParentId });
        await fetchMenus();
        toast.success("Menu moved successfully");
      } catch (error: any) {
        toast.error(error.message || "Failed to move menu");
        throw error;
      } finally {
        setLoading(false);
      }
    },
    [fetchMenus]
  );

  const reorderMenu = useCallback(
    async (id: string, newOrderIndex: number) => {
      setLoading(true);
      try {
        await menuApi.reorderMenu(id, { new_order_index: newOrderIndex });
        await fetchMenus();
        toast.success("Menu reordered successfully");
      } catch (error: any) {
        toast.error(error.message || "Failed to reorder menu");
        throw error;
      } finally {
        setLoading(false);
      }
    },
    [fetchMenus]
  );

  return (
    <MenuContext.Provider
      value={{
        menus,
        loading,
        selectedMenu,
        expandedMenus,
        searchQuery,
        setSearchQuery,
        fetchMenus,
        createMenu,
        updateMenu,
        deleteMenu,
        selectMenu,
        toggleExpand,
        expandAll,
        collapseAll,
        moveMenu,
        reorderMenu,
      }}
    >
      {children}
    </MenuContext.Provider>
  );
};
