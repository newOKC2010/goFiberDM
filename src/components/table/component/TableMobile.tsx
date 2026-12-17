import { ReactNode } from 'react';
import TableActions from './TableActions';

interface Column<T> {
  key: string;
  label: string;
  render?: (item: T) => ReactNode;
}

interface TableMobileProps<T> {
  columns: Column<T>[];
  data: T[];
  onView?: (item: T) => void;
  onEdit?: (item: T) => void;
  onDelete?: (item: T) => void;
  onPrint?: (item: T) => void;
  onToggleStatus?: (item: T) => void;
  getItemId: (item: T) => string | number;
  getItemStatus?: (item: T) => boolean;
  getRowClassName?: (item: T) => string;
  statusButtonText?: string;
  activeStatusText?: string;
  inactiveStatusText?: string;
  toggleBothWays?: boolean;
}

export default function TableMobile<T>({
  columns, data, onView, onEdit, onDelete, onPrint, onToggleStatus,
  getItemId, getItemStatus, getRowClassName, statusButtonText, activeStatusText, inactiveStatusText, toggleBothWays,
}: TableMobileProps<T>) {
  const hasActions = onView || onEdit || onDelete || onPrint || onToggleStatus;

  return (
    <div className="lg:hidden space-y-4">
      {data.map((item) => (
        <div key={getItemId(item)} className={`rounded-xl shadow-sm border border-gray-200 p-4 ${getRowClassName?.(item) ?? 'bg-white'}`}>
          {columns.map((col) => (
            <div 
              key={col.key} 
              className={`py-2 border-b border-gray-100 last:border-0 ${
                col.key === 'documents' ? 'block' : 'flex justify-between'
              }`}
            >
              <span className="text-sm font-bold text-gray-500 block mb-2">{col.label}:</span>
              <span className={`text-sm font-bold text-gray-700 ${col.key === 'documents' ? 'block' : ''}`}>
                {col.render ? col.render(item) : String((item as Record<string, unknown>)[col.key])}
              </span>
            </div>
          ))}
          {hasActions && (
            <div className="flex items-center justify-end gap-2 mt-4 pt-3 border-t border-gray-100">
              <TableActions
                item={item} onView={onView} onEdit={onEdit} onDelete={onDelete} onPrint={onPrint}
                onToggleStatus={onToggleStatus} getItemStatus={getItemStatus}
                statusButtonText={statusButtonText} activeStatusText={activeStatusText}
                inactiveStatusText={inactiveStatusText} toggleBothWays={toggleBothWays}
              />
            </div>
          )}
        </div>
      ))}
    </div>
  );
}
