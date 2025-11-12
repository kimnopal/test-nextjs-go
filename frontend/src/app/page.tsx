'use client';

import React, { useEffect, useState } from 'react';
import { Sidebar } from '@/components/Sidebar';
import { MenuTree } from '@/components/MenuTree';
import { MenuDetail } from '@/components/MenuDetail';
import { MenuForm } from '@/components/MenuForm';
import { DeleteConfirmation } from '@/components/DeleteConfirmation';
import { useMenuContext, MenuProvider } from '@/contexts/MenuContext';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Plus, Search, Loader2, Grid3x3 } from 'lucide-react';
import { Menu } from '@/types/menu';
import { Toaster } from '@/components/ui/sonner';

function MenuManagementContent() {
  const {
    menus,
    loading,
    selectedMenu,
    searchQuery,
    setSearchQuery,
    fetchMenus,
    deleteMenu,
    expandAll,
    collapseAll,
  } = useMenuContext();

  const [selectedRootMenu, setSelectedRootMenu] = useState<string>('all');
  const [formOpen, setFormOpen] = useState(false);
  const [editMenu, setEditMenu] = useState<Menu | null>(null);
  const [parentMenu, setParentMenu] = useState<Menu | null>(null);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [menuToDelete, setMenuToDelete] = useState<Menu | null>(null);
  const [deleteLoading, setDeleteLoading] = useState(false);

  useEffect(() => {
    fetchMenus();
  }, [fetchMenus]);

  const handleAddMenu = () => {
    setEditMenu(null);
    setParentMenu(null);
    setFormOpen(true);
  };

  const handleEdit = (menu: Menu) => {
    setEditMenu(menu);
    setParentMenu(null);
    setFormOpen(true);
  };

  const handleAddChild = (menu: Menu) => {
    setEditMenu(null);
    setParentMenu(menu);
    setFormOpen(true);
  };

  const handleDelete = (menu: Menu) => {
    setMenuToDelete(menu);
    setDeleteDialogOpen(true);
  };

  const handleConfirmDelete = async () => {
    if (!menuToDelete) return;
    setDeleteLoading(true);
    try {
      await deleteMenu(menuToDelete.id);
      setDeleteDialogOpen(false);
      setMenuToDelete(null);
    } catch (error) {
      // Error is already handled in context
    } finally {
      setDeleteLoading(false);
    }
  };

  const filteredMenus = selectedRootMenu === 'all' 
    ? menus 
    : menus.filter(menu => menu.id === selectedRootMenu);

  return (
    <div className="flex h-screen bg-gray-50 overflow-hidden">
      {/* Sidebar - Hidden on mobile */}
      <div className="hidden lg:block">
        <Sidebar />
      </div>

      {/* Main Content */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* Header */}
        <header className="bg-white border-b border-gray-200 px-6 py-4">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 bg-blue-600 rounded-lg flex items-center justify-center">
              <Grid3x3 className="w-6 h-6 text-white" />
            </div>
            <div>
              <div className="flex items-center gap-2 text-gray-500 text-sm mb-1">
                <span>Menus</span>
              </div>
              <h1 className="text-2xl font-bold text-gray-900">Menus</h1>
            </div>
          </div>
        </header>

        {/* Content Area */}
        <div className="flex-1 flex flex-col lg:flex-row gap-4 lg:gap-6 p-4 lg:p-6 overflow-hidden">
          {/* Left Panel - Menu Tree */}
          <div className="flex-1 bg-white rounded-lg shadow-sm border border-gray-200 flex flex-col overflow-hidden min-h-[400px] lg:min-h-0">
            <div className="p-4 border-b border-gray-200 space-y-4">
              {/* Menu Selector */}
              <div className="space-y-2">
                <label className="text-sm font-medium text-gray-700">Menu</label>
                <Select value={selectedRootMenu} onValueChange={setSelectedRootMenu}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">All Menus</SelectItem>
                    {menus.map((menu) => (
                      <SelectItem key={menu.id} value={menu.id}>
                        {menu.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              {/* Search */}
              <div className="relative">
                <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 w-4 h-4 text-gray-400" />
                <Input
                  type="text"
                  placeholder="Search menus..."
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  className="pl-10"
                />
              </div>

              {/* Action Buttons */}
              <div className="flex gap-2">
                <Button
                  onClick={expandAll}
                  variant="outline"
                  size="sm"
                  className="flex-1"
                  disabled={loading}
                >
                  Expand All
                </Button>
                <Button
                  onClick={collapseAll}
                  variant="outline"
                  size="sm"
                  className="flex-1"
                  disabled={loading}
                >
                  Collapse All
                </Button>
                <Button
                  onClick={handleAddMenu}
                  size="sm"
                  className="bg-blue-600 hover:bg-blue-700"
                  disabled={loading}
                >
                  <Plus className="w-4 h-4 mr-1" />
                  Add
                </Button>
              </div>
            </div>

            {/* Menu Tree */}
            <div className="flex-1 overflow-y-auto">
              {loading ? (
                <div className="flex items-center justify-center h-64">
                  <Loader2 className="w-8 h-8 animate-spin text-blue-600" />
                </div>
              ) : (
                <MenuTree
                  menus={filteredMenus}
                  onEdit={handleEdit}
                  onDelete={handleDelete}
                  onAddChild={handleAddChild}
                  searchQuery={searchQuery}
                />
              )}
            </div>
          </div>

          {/* Right Panel - Menu Details */}
          <div className="w-full lg:w-96 shrink-0">
            <MenuDetail menu={selectedMenu} />
          </div>
        </div>
      </div>

      {/* Dialogs */}
      <MenuForm
        open={formOpen}
        onOpenChange={setFormOpen}
        editMenu={editMenu}
        parentMenu={parentMenu}
      />
      <DeleteConfirmation
        open={deleteDialogOpen}
        onOpenChange={setDeleteDialogOpen}
        menu={menuToDelete}
        onConfirm={handleConfirmDelete}
        loading={deleteLoading}
      />
    </div>
  );
}

export default function Home() {
  return (
    <MenuProvider>
      <MenuManagementContent />
      <Toaster position="top-right" />
    </MenuProvider>
  );
}
