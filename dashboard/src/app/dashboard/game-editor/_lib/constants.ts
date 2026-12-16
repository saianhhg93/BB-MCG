export const ITEM_GROUP_OPTIONS = [
    { value: "all", label: "Tất cả" },
    { value: "equipment", label: "Trang bị" },
    { value: "consumable", label: "Dược phẩm" },
    { value: "box", label: "Túi quà" },
    { value: "material", label: "Nguyên liệu" },
    { value: "skillbook", label: "Sách kỹ năng" },
    { value: "other", label: "Khác" },
] as const

export const COLOR_QUALITY_LABELS: Record<number, string> = {
    [-1]: "Mặc định (-1)",
    0: "Trắng (0)",
    1: "Xanh lá (1)",
    2: "Xanh dương (2)",
    3: "Tím (3)",
    4: "Cam (4)",
    5: "Đỏ / Hoàng kim (5)",
}

export const COLOR_BADGE_CLASSES: Record<number, string> = {
    0: "bg-slate-100 text-slate-800 border-slate-300",
    1: "bg-emerald-100 text-emerald-800 border-emerald-300",
    2: "bg-sky-100 text-sky-800 border-sky-300",
    3: "bg-purple-100 text-purple-800 border-purple-300",
    4: "bg-amber-100 text-amber-800 border-amber-300",
    5: "bg-rose-100 text-rose-800 border-rose-300",
}

export const ELEMENT_LABELS: Record<number, string> = {
    0: "Vô hệ (0)",
    1: "Kim (1)",
    2: "Mộc (2)",
    3: "Thủy (3)",
    4: "Hỏa (4)",
    5: "Thổ (5)",
}

export const BUFF_PROP_LABELS: Record<number, string> = {
    0: "Không (0)",
    1: "Sức mạnh / Công vật lý (1)",
    2: "Thân pháp / Né (2)",
    3: "Thể lực / HP (3)",
    4: "Trí lực / Công phép (4)",
    5: "Tinh thần / MP (5)",
    6: "Công vật lý (6)",
    7: "Thủ vật lý (7)",
    8: "Công phép (8)",
    9: "Thủ phép (9)",
    10: "Tốc độ (10)",
    11: "HP tối đa (11)",
    12: "MP tối đa (12)",
    13: "Chính xác (13)",
    14: "Né tránh (14)",
    15: "Bạo kích (15)",
    27: "Tăng sát thương % (27)",
}

export const CLASS_LABELS: Record<number, string> = {
    1: "Kiếm Khách",
    2: "Thuật Sĩ",
    3: "Xạ Thủ",
    4: "Thích Khách",
    5: "Y Sư",
}

export function formatColorLabel(color: number | null | undefined): string {
    const val = Number(color ?? 0)
    return COLOR_QUALITY_LABELS[val] || `Màu ${val}`
}
