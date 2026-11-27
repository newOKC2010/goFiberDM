interface ComingSoonProps {
  title: string;
  icon: string;
  description?: string;
}

export default function ComingSoon({ title, icon, description }: ComingSoonProps) {
  return (
    <div className="min-h-full flex items-center justify-center p-8">
      <div className="text-center space-y-5 max-w-sm">

        {/* Icon */}
        <div className="flex justify-center">
          <div className="relative">
            <div className="absolute inset-0 rounded-3xl bg-emerald-400/20 blur-xl scale-110" />
            <div className="relative w-24 h-24 rounded-3xl bg-gradient-to-br from-emerald-500 to-teal-600 flex items-center justify-center shadow-xl">
              <span className="material-symbols-outlined text-white"
                style={{ fontVariationSettings: "'wght' 600", fontSize: '3rem' }}>
                {icon}
              </span>
            </div>
          </div>
        </div>

        {/* Title + badge */}
        <div className="space-y-2">
          <h1 className="text-xl font-bold text-gray-800">{title}</h1>
          <div className="inline-flex items-center gap-2 bg-amber-50 border border-amber-200 text-amber-700 rounded-full px-4 py-1.5 text-sm font-bold">
            <span className="material-symbols-outlined text-base"
              style={{ fontVariationSettings: "'wght' 600" }}>
              construction
            </span>
            กำลังพัฒนา
          </div>
        </div>

        {description && (
          <p className="text-gray-500 font-bold text-sm leading-relaxed">{description}</p>
        )}
      </div>
    </div>
  );
}
