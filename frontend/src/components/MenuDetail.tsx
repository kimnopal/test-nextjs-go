'use client';

import React, { useState, useEffect } from 'react';
import { Menu } from '@/types/menu';
import { useMenuContext } from '@/contexts/MenuContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Card } from '@/components/ui/card';

interface MenuDetailProps {
  menu: Menu | null;
}

export const MenuDetail: React.FC<MenuDetailProps> = ({ menu }) => {
  const { updateMenu, menus } = useMenuContext();
  const [name, setName] = useState('');
  const [parentId, setParentId] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (menu) {
      setName(menu.name);
      setParentId(menu.parent_id);
    }
  }, [menu]);

  const getAllMenusFlat = (menuList: Menu[]): Menu[] => {
    const result: Menu[] = [];
    const traverse = (items: Menu[]) => {
      items.forEach((item) => {
        // Exclude the selected menu to prevent circular reference
        if (!menu || item.id !== menu.id) {
          result.push(item);
        }
        if (item.children && item.children.length > 0) {
          traverse(item.children);
        }
      });
    };
    traverse(menuList);
    return result;
  };

  const flatMenus = getAllMenusFlat(menus);

  const getParentMenuName = () => {
    if (!menu?.parent_id) return 'Root Level';
    const findMenu = (menuList: Menu[], id: string): Menu | null => {
      for (const item of menuList) {
        if (item.id === id) return item;
        if (item.children) {
          const found = findMenu(item.children, id);
          if (found) return found;
        }
      }
      return null;
    };
    const parent = findMenu(menus, menu.parent_id);
    return parent?.name || 'Unknown';
  };

  const handleSave = async () => {
    if (!menu || !name.trim()) return;

    setLoading(true);
    try {
      await updateMenu(menu.id, { name: name.trim(), parent_id: parentId });
    } catch (error) {
      // Error is already handled in context
    } finally {
      setLoading(false);
    }
  };

  if (!menu) {
    return (
      <Card className="p-6">
        <div className="text-center text-gray-500">
          <p className="text-sm">Select a menu item to view details</p>
        </div>
      </Card>
    );
  }

  return (
    <Card className="p-6">
      <div className="space-y-6">
        <div className="space-y-2">
          <label className="text-sm font-medium text-gray-600">MenuID</label>
          <div className="p-3 bg-gray-50 rounded-md">
            <p className="text-sm text-gray-700 font-mono break-all">{menu.id}</p>
          </div>
        </div>

        <div className="space-y-2">
          <label className="text-sm font-medium text-gray-600">Depth</label>
          <div className="p-3 bg-gray-50 rounded-md">
            <p className="text-sm text-gray-700">{menu.depth}</p>
          </div>
        </div>

        <div className="space-y-2">
          <label className="text-sm font-medium text-gray-600">Parent Data</label>
          <div className="p-3 bg-gray-50 rounded-md">
            <p className="text-sm text-gray-700">{getParentMenuName()}</p>
          </div>
        </div>

        <div className="space-y-2">
          <label htmlFor="edit-name" className="text-sm font-medium text-gray-600">
            Name
          </label>
          <Input
            id="edit-name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Enter menu name"
            maxLength={255}
            disabled={loading}
          />
        </div>

        <div className="space-y-2">
          <label htmlFor="edit-parent" className="text-sm font-medium text-gray-600">
            Parent Menu
          </label>
          <Select
            value={parentId || 'root'}
            onValueChange={(value) => setParentId(value === 'root' ? null : value)}
            disabled={loading}
          >
            <SelectTrigger id="edit-parent">
              <SelectValue placeholder="Select parent menu" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="root">Root Level</SelectItem>
              {flatMenus.map((m) => (
                <SelectItem key={m.id} value={m.id}>
                  {'─'.repeat(m.depth)} {m.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>

        <Button
          onClick={handleSave}
          disabled={loading || !name.trim()}
          className="w-full bg-blue-600 hover:bg-blue-700"
        >
          {loading ? 'Saving...' : 'Save'}
        </Button>
      </div>
    </Card>
  );
};

