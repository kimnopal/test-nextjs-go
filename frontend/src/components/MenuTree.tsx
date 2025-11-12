'use client';

import React from 'react';
import { Menu } from '@/types/menu';
import { MenuItem } from './MenuItem';
import { DragDropContext, Droppable, Draggable, DropResult } from '@hello-pangea/dnd';
import { useMenuContext } from '@/contexts/MenuContext';

interface MenuTreeProps {
  menus: Menu[];
  onEdit: (menu: Menu) => void;
  onDelete: (menu: Menu) => void;
  onAddChild: (parentMenu: Menu) => void;
  searchQuery?: string;
}

export const MenuTree: React.FC<MenuTreeProps> = ({
  menus,
  onEdit,
  onDelete,
  onAddChild,
  searchQuery = '',
}) => {
  const { moveMenu, reorderMenu } = useMenuContext();

  // Filter menus based on search query
  const filterMenus = (menuList: Menu[], query: string): Menu[] => {
    if (!query) return menuList;

    const lowerQuery = query.toLowerCase();
    return menuList
      .map((menu) => {
        const matchesName = menu.name.toLowerCase().includes(lowerQuery);
        const filteredChildren = menu.children
          ? filterMenus(menu.children, query)
          : [];

        if (matchesName || filteredChildren.length > 0) {
          return {
            ...menu,
            children: filteredChildren,
          };
        }
        return null;
      })
      .filter((menu): menu is Menu => menu !== null);
  };

  const filteredMenus = filterMenus(menus, searchQuery);

  const handleDragEnd = async (result: DropResult) => {
    if (!result.destination) return;

    const { source, destination, draggableId } = result;

    // If dropped in the same position, do nothing
    if (
      source.droppableId === destination.droppableId &&
      source.index === destination.index
    ) {
      return;
    }

    try {
      // For simplicity, we'll use reorder if in the same parent
      // In a real implementation, you'd need to handle parent changes too
      await reorderMenu(draggableId, destination.index);
    } catch (error) {
      console.error('Failed to reorder menu:', error);
    }
  };

  if (filteredMenus.length === 0) {
    return (
      <div className="flex items-center justify-center h-64 text-gray-500">
        <div className="text-center">
          <p className="text-sm">No menus found</p>
          {searchQuery && (
            <p className="text-xs mt-2">Try adjusting your search query</p>
          )}
        </div>
      </div>
    );
  }

  return (
    <DragDropContext onDragEnd={handleDragEnd}>
      <Droppable droppableId="menu-tree">
        {(provided) => (
          <div
            ref={provided.innerRef}
            {...provided.droppableProps}
            className="space-y-1"
          >
            {filteredMenus.map((menu, index) => (
              <Draggable key={menu.id} draggableId={menu.id} index={index}>
                {(provided, snapshot) => (
                  <MenuItem
                    menu={menu}
                    level={0}
                    onEdit={onEdit}
                    onDelete={onDelete}
                    onAddChild={onAddChild}
                    provided={provided}
                    isDragging={snapshot.isDragging}
                  />
                )}
              </Draggable>
            ))}
            {provided.placeholder}
          </div>
        )}
      </Droppable>
    </DragDropContext>
  );
};

