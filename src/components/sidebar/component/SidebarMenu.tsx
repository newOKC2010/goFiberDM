import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';

interface MenuItem {
  name: string;
  icon: string;
  path?: string;
  badge?: number;
  children?: MenuItem[];
}

interface SidebarMenuProps {
  menus: MenuItem[];
  currentPath: string;
  onMenuClick: (path: string) => void;
}

export default function SidebarMenu({ menus, currentPath, onMenuClick }: SidebarMenuProps) {
  const router = useRouter();
  const [openMenus, setOpenMenus] = useState<string[]>(
    () => menus.filter(m => m.children?.some(c => c.path === currentPath)).map(m => m.name)
  );

  // auto-open menu ที่มี child active — เฉพาะตอนเปลี่ยนหน้า/เมนูเพิ่งโหลด
  // (ไม่บังคับเปิดทุก render → ผู้ใช้กดปิดเมนูของหน้าปัจจุบันได้)
  const activeMenu = menus.find(m => m.children?.some(c => c.path === currentPath))?.name;
  const activeKey  = activeMenu ? `${activeMenu}|${currentPath}` : '';
  const [syncedKey, setSyncedKey] = useState(activeKey);
  if (activeKey !== syncedKey) {
    setSyncedKey(activeKey);
    if (activeMenu) setOpenMenus(prev => prev.includes(activeMenu) ? prev : [...prev, activeMenu]);
  }

  // prefetch ทุกหน้าเมนูไว้เบื้องหลัง — กดเปลี่ยนหน้าแล้วไม่ต้องรอโหลด (แก้ delay บน Vercel)
  useEffect(() => {
    menus.forEach(m => m.children?.forEach(c => c.path && router.prefetch(c.path)));
  }, [menus, router]);

  const toggleMenu = (name: string) =>
    setOpenMenus(prev => prev.includes(name) ? prev.filter(m => m !== name) : [...prev, name]);

  const isActive      = (path?: string)   => path === currentPath;
  const isChildActive = (children?: MenuItem[]) => children?.some(c => c.path === currentPath);
  const isOpen        = (menu: MenuItem)  => openMenus.includes(menu.name);

  return (
    <nav className="flex-1 overflow-y-auto p-4 space-y-2">
      {menus.map((menu) => (
        <div key={menu.path || menu.name}>
          <button
            onClick={() => menu.children ? toggleMenu(menu.name) : menu.path && onMenuClick(menu.path)}
            className={`w-full flex items-center gap-3 px-4 py-3 rounded-xl font-bold transition-all duration-200 cursor-pointer
              ${isActive(menu.path)
                ? 'bg-emerald-100 text-emerald-700 shadow-sm'
                : isChildActive(menu.children)
                  ? 'text-emerald-700 hover:bg-emerald-50/50'
                  : 'text-gray-600 hover:bg-emerald-50/50 hover:scale-105 hover:shadow-md'
              }`}
          >
            <span className="material-symbols-outlined" style={{ fontVariationSettings: "'wght' 700" }}>
              {menu.icon}
            </span>
            <span className="flex-1 text-left">{menu.name}</span>
            {menu.children && (
              <span className="material-symbols-outlined text-sm">
                {isOpen(menu) ? 'expand_less' : 'expand_more'}
              </span>
            )}
          </button>

          {menu.children && (
            <div
              className={`overflow-hidden transition-all duration-300 ease-in-out ${
                isOpen(menu) ? 'max-h-96 opacity-100' : 'max-h-0 opacity-0'
              }`}
            >
              <div className="mt-1 ml-4 space-y-1">
                {menu.children.map((child) => (
                  <button
                    key={child.path}
                    onClick={() => child.path && onMenuClick(child.path)}
                    className={`w-full flex items-center gap-3 px-4 py-2 rounded-lg font-bold text-sm transition-all duration-200 cursor-pointer
                      ${isActive(child.path)
                        ? 'bg-emerald-100 text-emerald-700 shadow-sm'
                        : 'text-gray-500 hover:bg-emerald-50/50'
                    }`}
                  >
                    <span className="material-symbols-outlined text-sm" style={{ fontVariationSettings: "'wght' 700" }}>
                      {child.icon}
                    </span>
                    <span className="flex-1 text-left">{child.name}</span>
                    {!!child.badge && child.badge > 0 && (
                      <span className="min-w-5 h-5 px-1 bg-red-500 text-white text-xs font-bold rounded-full flex items-center justify-center">
                        {child.badge > 99 ? '99+' : child.badge}
                      </span>
                    )}
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>
      ))}
    </nav>
  );
}
