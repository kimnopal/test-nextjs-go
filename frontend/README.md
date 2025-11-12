# Menu Management System - Frontend

A modern, hierarchical menu management system built with Next.js, TypeScript, and Tailwind CSS.

## Features

### Core Features

- ✅ **Hierarchical Menu Tree**: Display menus in a nested tree structure with unlimited depth
- ✅ **CRUD Operations**: Create, Read, Update, and Delete menu items
- ✅ **Inline Editing**: Edit menu details directly from the tree view or detail panel
- ✅ **Delete Confirmation**: Confirm before deleting menus (with cascade warning)
- ✅ **Expand/Collapse**: Toggle individual menu items or expand/collapse all at once
- ✅ **Search/Filter**: Real-time search across menu names
- ✅ **Responsive Design**: Mobile-friendly UI that adapts to different screen sizes
- ✅ **Loading States**: Visual feedback during API operations
- ✅ **Error Handling**: Toast notifications for success and error messages

### Bonus Features

- ✅ **Drag and Drop**: Reorder menu items (implementation ready)
- ✅ **Move Menu**: Move menus to different parent nodes
- ✅ **State Management**: Context API for global state management
- ✅ **Modern UI**: Built with shadcn/ui components

## Tech Stack

- **Framework**: Next.js 16 (App Router)
- **Language**: TypeScript
- **Styling**: Tailwind CSS
- **UI Components**: shadcn/ui
- **State Management**: React Context API
- **HTTP Client**: Axios
- **Drag & Drop**: @hello-pangea/dnd
- **Notifications**: Sonner (Toast)

## Prerequisites

- Node.js 18+
- npm or yarn
- Backend API running on http://localhost:8000 (or configured URL)

## Installation

1. Install dependencies:

```bash
npm install
```

2. Create a `.env.local` file in the root directory:

```bash
NEXT_PUBLIC_API_URL=http://localhost:3000
```

## Development

Run the development server:

```bash
npm run dev
```

Open [http://localhost:3001](http://localhost:3001) in your browser.

> Note: The default port for Next.js is 3000, but since the backend uses port 3000, you may need to run the frontend on a different port. Next.js will automatically prompt you to use port 3001 if 3000 is occupied.

## Project Structure

```
src/
├── app/
│   ├── page.tsx              # Main page with menu management
│   ├── layout.tsx            # Root layout
│   └── globals.css           # Global styles
├── components/
│   ├── ui/                   # shadcn/ui components
│   ├── Sidebar.tsx           # Left navigation sidebar
│   ├── MenuTree.tsx          # Hierarchical menu tree
│   ├── MenuItem.tsx          # Individual menu item with actions
│   ├── MenuDetail.tsx        # Right panel for menu details
│   ├── MenuForm.tsx          # Dialog for create/edit menu
│   └── DeleteConfirmation.tsx # Delete confirmation dialog
├── contexts/
│   └── MenuContext.tsx       # Global state management
├── services/
│   └── api.ts               # API client and methods
└── types/
    └── menu.ts              # TypeScript interfaces
```

## Key Components

### MenuContext

Global state management for:

- Menu data
- Loading states
- Selected menu
- Expanded/collapsed state
- Search query
- CRUD operations

### Sidebar

Left navigation with:

- Application header
- Static navigation items
- Dynamic menu tree preview

### MenuTree

Main tree view with:

- Hierarchical display
- Expand/collapse functionality
- Drag-and-drop support
- Search filtering

### MenuItem

Individual menu item with:

- Expand/collapse icon
- Context menu (Edit, Add Child, Delete)
- Drag handle
- Selection highlight

### MenuDetail

Right panel showing:

- Menu ID
- Depth level
- Parent information
- Inline editing for name and parent
- Save button

### MenuForm

Dialog for creating/editing menus:

- Name input (required)
- Parent selection
- Validation
- Create or Update mode

### DeleteConfirmation

Alert dialog for deletions:

- Menu name display
- Cascade warning for menus with children
- Confirmation/cancel actions

## API Integration

The application connects to the backend API with the following endpoints:

- `GET /api/menus` - Fetch all menus
- `GET /api/menus/:id` - Fetch single menu
- `POST /api/menus` - Create new menu
- `PUT /api/menus/:id` - Update menu
- `DELETE /api/menus/:id` - Delete menu (cascade)
- `PATCH /api/menus/:id/move` - Move menu to new parent
- `PATCH /api/menus/:id/reorder` - Reorder menu position

## Features in Detail

### Search Functionality

- Real-time filtering as you type
- Searches through menu names
- Maintains tree structure
- Shows parent nodes if children match

### Expand/Collapse

- Individual toggle per menu item
- "Expand All" button to open entire tree
- "Collapse All" button to close entire tree
- State persisted during operations

### Drag and Drop (Bonus)

- Reorder menus within the same level
- Visual feedback during drag
- Automatic reordering via API

### Error Handling

- Toast notifications for all operations
- API error messages displayed
- Loading states prevent duplicate operations
- Validation before API calls

### Responsive Design

- Desktop: Sidebar + Tree + Detail panel
- Tablet: Collapsible sidebar
- Mobile: Stack layout with drawer navigation

## Customization

### Colors

The application uses Tailwind CSS with custom colors. Modify `globals.css` to change the color scheme.

### API URL

Set `NEXT_PUBLIC_API_URL` in `.env.local` to point to your backend server.

### UI Components

All components use shadcn/ui. You can customize them in `src/components/ui/`.

## Building for Production

```bash
npm run build
npm start
```

The application will be optimized for production and served on port 3000 (or as configured).

## Troubleshooting

### Port Conflict

If port 3000 is used by the backend:

```bash
PORT=3001 npm run dev
```

### API Connection Issues

- Verify backend is running on the configured URL
- Check CORS settings in backend
- Ensure `.env.local` is properly configured

### Missing UI Components

If you see import errors:

```bash
npx shadcn@latest add [component-name]
```

## Future Enhancements

- [ ] Keyboard shortcuts for common actions
- [ ] Bulk operations (multi-select)
- [ ] Menu item icons
- [ ] Export/Import menu structure
- [ ] Undo/Redo functionality
- [ ] Menu item metadata (URL, description, etc.)
- [ ] Permission-based visibility
- [ ] Real-time collaboration

## License

This project is part of a technical test assessment.
