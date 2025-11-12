'use client';

import React, { useState } from 'react';
import { ChevronRight, ChevronDown, MoreVertical, Edit, Trash2, Plus, GripVertical } from 'lucide-react';
import { Menu } from '@/types/menu';
import { useMenuContext } from '@/contexts/MenuContext';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { DraggableProvided } from '@hello-pangea/dnd';

interface MenuItemProps {
  menu: Menu;
  level: number;
  onEdit: (menu: Menu) => void;
  onDelete: (menu: Menu) => void;
  onAddChild: (parentMenu: Menu) => void;
  provided?: DraggableProvided;
  isDragging?: boolean;
}

export const MenuItem: React.FC<MenuItemProps> = ({
  menu,
  level,
  onEdit,
  onDelete,
  onAddChild,
  provided,
  isDragging = false,
}) => {
  const { selectedMenu, selectMenu, expandedMenus, toggleExpand } = useMenuContext();
  const hasChildren = menu.children && menu.children.length > 0;
  const isExpanded = expandedMenus.has(menu.id);
  const isSelected = selectedMenu?.id === menu.id;

  return (
    <div
      ref={provided?.innerRef}
      {...provided?.draggableProps}
      className={`${isDragging ? 'opacity-50' : ''}`}
    >
      <div
        className={`flex items-center gap-2 px-4 py-2 hover:bg-gray-50 cursor-pointer transition-colors border-l-2 ${
          isSelected ? 'border-l-blue-600 bg-blue-50' : 'border-l-transparent'
        }`}
        style={{ paddingLeft: `${level * 24 + 16}px` }}
        onClick={() => selectMenu(menu)}
      >
        {/* Drag Handle */}
        <div {...provided?.dragHandleProps} className="cursor-grab active:cursor-grabbing">
          <GripVertical className="w-4 h-4 text-gray-400" />
        </div>

        {/* Expand/Collapse Icon */}
        <button
          onClick={(e) => {
            e.stopPropagation();
            if (hasChildren) {
              toggleExpand(menu.id);
            }
          }}
          className="flex-shrink-0"
        >
          {hasChildren ? (
            isExpanded ? (
              <ChevronDown className="w-4 h-4 text-gray-600" />
            ) : (
              <ChevronRight className="w-4 h-4 text-gray-600" />
            )
          ) : (
            <div className="w-4 h-4" />
          )}
        </button>

        {/* Menu Name */}
        <span className="flex-1 text-sm text-gray-800 truncate">{menu.name}</span>

        {/* Actions Dropdown */}
        <DropdownMenu>
          <DropdownMenuTrigger
            onClick={(e) => e.stopPropagation()}
            className="flex-shrink-0 p-1 hover:bg-gray-200 rounded transition-colors"
          >
            <MoreVertical className="w-4 h-4 text-gray-600" />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onClick={() => onEdit(menu)}>
              <Edit className="w-4 h-4 mr-2" />
              Edit
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => onAddChild(menu)}>
              <Plus className="w-4 h-4 mr-2" />
              Add Child
            </DropdownMenuItem>
            <DropdownMenuItem onClick={() => onDelete(menu)} className="text-red-600">
              <Trash2 className="w-4 h-4 mr-2" />
              Delete
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>

      {/* Render Children */}
      {hasChildren && isExpanded && (
        <div>
          {menu.children!.map((child) => (
            <MenuItem
              key={child.id}
              menu={child}
              level={level + 1}
              onEdit={onEdit}
              onDelete={onDelete}
              onAddChild={onAddChild}
            />
          ))}
        </div>
      )}
    </div>
  );
};

