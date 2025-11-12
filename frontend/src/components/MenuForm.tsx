'use client';

import React, { useState, useEffect } from 'react';
import { Menu } from '@/types/menu';
import { useMenuContext } from '@/contexts/MenuContext';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';

interface MenuFormProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  editMenu?: Menu | null;
  parentMenu?: Menu | null;
}

export const MenuForm: React.FC<MenuFormProps> = ({
  open,
  onOpenChange,
  editMenu = null,
  parentMenu = null,
}) => {
  const { createMenu, updateMenu, menus } = useMenuContext();
  const [name, setName] = useState('');
  const [parentId, setParentId] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (editMenu) {
      setName(editMenu.name);
      setParentId(editMenu.parent_id);
    } else if (parentMenu) {
      setName('');
      setParentId(parentMenu.id);
    } else {
      setName('');
      setParentId(null);
    }
  }, [editMenu, parentMenu, open]);

  const getAllMenusFlat = (menuList: Menu[]): Menu[] => {
    const result: Menu[] = [];
    const traverse = (items: Menu[]) => {
      items.forEach((item) => {
        // Exclude the menu being edited from parent options to prevent circular reference
        if (!editMenu || item.id !== editMenu.id) {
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

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!name.trim()) return;

    setLoading(true);
    try {
      if (editMenu) {
        await updateMenu(editMenu.id, { name: name.trim(), parent_id: parentId });
      } else {
        await createMenu({ name: name.trim(), parent_id: parentId });
      }
      onOpenChange(false);
      setName('');
      setParentId(null);
    } catch (error) {
      // Error is already handled in context
    } finally {
      setLoading(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[425px]">
        <form onSubmit={handleSubmit}>
          <DialogHeader>
            <DialogTitle>
              {editMenu ? 'Edit Menu' : parentMenu ? 'Add Child Menu' : 'Add New Menu'}
            </DialogTitle>
            <DialogDescription>
              {editMenu
                ? 'Update the menu details below.'
                : 'Enter the details for the new menu item.'}
            </DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            <div className="grid gap-2">
              <label htmlFor="name" className="text-sm font-medium">
                Menu Name <span className="text-red-500">*</span>
              </label>
              <Input
                id="name"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="Enter menu name"
                required
                maxLength={255}
                disabled={loading}
              />
            </div>
            <div className="grid gap-2">
              <label htmlFor="parent" className="text-sm font-medium">
                Parent Menu
              </label>
              <Select
                value={parentId || 'root'}
                onValueChange={(value) => setParentId(value === 'root' ? null : value)}
                disabled={loading || !!parentMenu}
              >
                <SelectTrigger>
                  <SelectValue placeholder="Select parent menu" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="root">Root Level</SelectItem>
                  {flatMenus.map((menu) => (
                    <SelectItem key={menu.id} value={menu.id}>
                      {'─'.repeat(menu.depth)} {menu.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {parentMenu && (
                <p className="text-xs text-gray-500">
                  Child of: {parentMenu.name}
                </p>
              )}
            </div>
          </div>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={loading}
            >
              Cancel
            </Button>
            <Button type="submit" disabled={loading || !name.trim()}>
              {loading ? 'Saving...' : editMenu ? 'Update' : 'Create'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
};

