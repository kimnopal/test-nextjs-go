'use client';

import React from 'react';
import { Menu as MenuIcon, Folder, Code, Grid3x3, Users, UserPlus, GitBranch } from 'lucide-react';
import { Menu } from '@/types/menu';
import { useMenuContext } from '@/contexts/MenuContext';

export const Sidebar: React.FC = () => {
  const { menus, selectedMenu, selectMenu, expandedMenus, toggleExpand } = useMenuContext();

  const renderMenuItem = (menu: Menu, level: number = 0) => {
    const hasChildren = menu.children && menu.children.length > 0;
    const isExpanded = expandedMenus.has(menu.id);
    const isSelected = selectedMenu?.id === menu.id;

    return (
      <div key={menu.id}>
        <button
          onClick={() => {
            selectMenu(menu);
            if (hasChildren) {
              toggleExpand(menu.id);
            }
          }}
          className={`w-full flex items-center gap-2 px-4 py-2 text-sm text-left transition-colors ${
            isSelected
              ? 'bg-white text-blue-600 font-medium'
              : 'text-white/90 hover:bg-white/10'
          }`}
          style={{ paddingLeft: `${level * 16 + 16}px` }}
        >
          {hasChildren && (
            <span className="text-xs">
              {isExpanded ? '▼' : '▶'}
            </span>
          )}
          {level === 0 ? (
            <Folder className="w-4 h-4" />
          ) : level === 1 ? (
            <Grid3x3 className="w-4 h-4" />
          ) : level === 2 ? (
            <Code className="w-4 h-4" />
          ) : (
            <MenuIcon className="w-4 h-4" />
          )}
          <span className="flex-1 truncate">{menu.name}</span>
        </button>
        {hasChildren && isExpanded && (
          <div>
            {menu.children!.map((child) => renderMenuItem(child, level + 1))}
          </div>
        )}
      </div>
    );
  };

  return (
    <aside className="w-64 bg-gradient-to-b from-blue-600 to-blue-700 text-white flex flex-col h-screen overflow-hidden">
      {/* Header */}
      <div className="p-4 border-b border-white/10">
        <div className="flex items-center gap-2">
          <div className="w-10 h-10 bg-white/20 rounded-lg flex items-center justify-center">
            <Grid3x3 className="w-6 h-6" />
          </div>
          <div>
            <h1 className="text-sm font-semibold">Sistem Teknologi</h1>
            <p className="text-xs text-white/70">Informasi Kamal</p>
          </div>
        </div>
      </div>

      {/* Navigation Items */}
      <nav className="flex-1 overflow-y-auto py-4">
        <div className="space-y-1">
          <button className="w-full flex items-center gap-3 px-4 py-2 text-sm text-white/90 hover:bg-white/10 transition-colors">
            <Folder className="w-4 h-4" />
            <span>Systems</span>
          </button>
          <button className="w-full flex items-center gap-3 px-4 py-2 text-sm text-white/90 hover:bg-white/10 transition-colors">
            <Code className="w-4 h-4" />
            <span>System Code</span>
          </button>
          <button className="w-full flex items-center gap-3 px-4 py-2 text-sm text-white/90 hover:bg-white/10 transition-colors">
            <Grid3x3 className="w-4 h-4" />
            <span>Properties</span>
          </button>
          <button className="w-full flex items-center gap-3 px-4 py-2 text-sm text-white bg-white/20 font-medium transition-colors">
            <MenuIcon className="w-4 h-4" />
            <span>Menus</span>
          </button>
          <button className="w-full flex items-center gap-3 px-4 py-2 text-sm text-white/90 hover:bg-white/10 transition-colors">
            <GitBranch className="w-4 h-4" />
            <span>API List</span>
          </button>
        </div>

        <div className="mt-6 pt-6 border-t border-white/10">
          <button className="w-full flex items-center gap-3 px-4 py-2 text-sm text-white/90 hover:bg-white/10 transition-colors">
            <Users className="w-4 h-4" />
            <span>Users & Group</span>
          </button>
          <button className="w-full flex items-center gap-3 px-4 py-2 text-sm text-white/90 hover:bg-white/10 transition-colors">
            <UserPlus className="w-4 h-4" />
            <span>Competition</span>
          </button>
        </div>

        {/* Dynamic Menu Tree */}
        {menus.length > 0 && (
          <div className="mt-6 pt-6 border-t border-white/10">
            <div className="px-4 py-2 text-xs font-semibold text-white/50 uppercase">
              Menu Tree
            </div>
            {menus.map((menu) => renderMenuItem(menu))}
          </div>
        )}
      </nav>
    </aside>
  );
};

