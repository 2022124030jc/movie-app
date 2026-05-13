# -*- coding: utf-8 -*-
"""Generate 3 UML-style diagrams for movie-app project."""
import matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
import matplotlib.patches as mpatches
from matplotlib.patches import FancyBboxPatch, FancyArrowPatch
import numpy as np
import os

OUT = os.path.dirname(os.path.abspath(__file__))
os.makedirs(OUT, exist_ok=True)

# ─── Global font config ───
plt.rcParams['font.sans-serif'] = ['Microsoft YaHei', 'SimHei', 'DejaVu Sans']
plt.rcParams['axes.unicode_minus'] = False

# ═══════════════════════════════════════════════════════════════════
#  Shared helpers
# ═══════════════════════════════════════════════════════════════════
def add_shadow(ax, x, y, w, h, radius=0.15, color='#00000012', dx=0.06, dy=-0.06):
    """Draw a subtle drop-shadow behind a box."""
    shadow = FancyBboxPatch((x + dx, y + dy), w, h,
                            boxstyle=f"round,pad={radius}",
                            facecolor=color, edgecolor='none', zorder=0)
    ax.add_patch(shadow)


def draw_title(ax, text, x, y, fontsize=22):
    """Draw a styled title with a decorative underline."""
    ax.text(x, y, text, fontsize=fontsize, ha='center', va='center',
            fontweight='bold', color='#1a1a2e')
    # Decorative underline
    tw = len(text) * fontsize * 0.028  # approximate text width
    ax.plot([x - tw/2, x + tw/2], [y - 0.35, y - 0.35],
            color='#4A90D9', lw=2.5, solid_capstyle='round')


def arrow_down(ax, x, y_from, y_to, color='#445566', lw=2.0):
    """Draw a downward arrow with a clean triangular head."""
    ax.annotate('', xy=(x, y_to), xytext=(x, y_from),
                arrowprops=dict(arrowstyle='-|>', color=color, lw=lw,
                                mutation_scale=14))


def arrow_curve(ax, x1, y1, x2, y2, color='#888', lw=1.5, style='-|>',
                linestyle='-', label=''):
    """Draw a curved arrow with optional label."""
    ax.annotate('', xy=(x2, y2), xytext=(x1, y1),
                arrowprops=dict(arrowstyle=style, color=color, lw=lw,
                                connectionstyle='arc3,rad=0.08',
                                linestyle=linestyle,
                                mutation_scale=12))
    if label:
        mx, my = (x1 + x2) / 2, (y1 + y2) / 2
        ax.text(mx, my + 0.18, label, fontsize=7, ha='center',
                color='#555', style='italic',
                bbox=dict(boxstyle='round,pad=0.15', fc='white', ec='none', alpha=0.8))


# ═══════════════════════════════════════════════════════════════════
#  Diagram 1: System Architecture Diagram (系统体系结构图)
# ═══════════════════════════════════════════════════════════════════
def draw_architecture():
    fig, ax = plt.subplots(figsize=(24, 22))
    ax.set_xlim(0, 24)
    ax.set_ylim(0, 22)
    ax.axis('off')
    fig.patch.set_facecolor('#FAFCFE')

    draw_title(ax, '电影推荐社区系统 — 系统体系结构图', 11, 21.2, fontsize=22)

    layer_colors = ['#EBF5FB', '#D6EAF8', '#AED6F1', '#85C1E9', '#5DADE2']
    layer_borders = ['#2E86C1', '#2E86C1', '#2471A3', '#1A5276', '#1A5276']
    badge_colors = ['#2E86C1', '#2E86C1', '#2471A3', '#1A5276', '#1A5276']

    layers = [
        # Presentation: 6 items → need ~2.8h
        (18.8, 2.8, layer_colors[0], layer_borders[0], badge_colors[0],
         '表示层  Presentation Layer', [
             ('微信小程序 (WeChat Mini-Program)', [
                 '首页 (推荐 / 热门 / 最新)',
                 '电影详情',
                 '电影列表 (搜索 / 筛选)',
                 '个人中心',
                 '登录 / 偏好设置',
                 '管理后台']),
         ]),
        # API Gateway: 4 items → 2.2h
        (15.6, 2.2, layer_colors[1], layer_borders[1], badge_colors[1],
         '接口网关层  API Gateway', [
             ('Gin HTTP Router + Middleware', [
                 '路由分发',
                 'JWT 认证中间件',
                 'CORS 中间件',
                 '请求日志中间件']),
         ]),
        # Business Logic: 2 groups × 4 items → 2.8h
        (12.0, 2.8, layer_colors[2], layer_borders[2], badge_colors[2],
         '业务逻辑层  Business Logic', [
             ('Controller 控制器层', [
                 'UserController',
                 'MovieController',
                 'InteractionController',
                 'RecommendationController']),
             ('Service 服务层', [
                 'UserService',
                 'MovieService',
                 'InteractionService',
                 'RecommendationService']),
         ]),
        # Data Access: split into 2 groups to avoid overflow → 2.8h
        (8.4, 2.8, layer_colors[3], layer_borders[3], badge_colors[3],
         '数据访问层  Data Access', [
             ('Repository (用户/互动)', [
                 'UserRepo',
                 'MovieRepo',
                 'RatingRepo',
                 'FavoriteRepo',
                 'CommentRepo']),
             ('Repository (推荐/类型)', [
                 'GenreRepo',
                 'UserPreferenceRepo',
                 'RecommendationRepo']),
         ]),
        # Data Storage: 2 groups × 2-3 items → 2.6h
        (5.0, 2.6, layer_colors[4], layer_borders[4], badge_colors[4],
         '数据存储层  Data Storage', [
             ('MySQL 8.0', [
                 '用户 / 电影 / 评分 / 评论',
                 '收藏 / 推荐等 10 张表']),
             ('Redis 7.0', [
                 '推荐结果缓存 (24h)',
                 '相似度矩阵',
                 '会话管理']),
         ]),
    ]

    box_w = 14.0
    box_x = 3.5

    for idx, (y_center, h, bg, border, badge_c, title, groups) in enumerate(layers):
        add_shadow(ax, box_x, y_center - h/2, box_w, h, radius=0.2,
                   color='#1a527620', dx=0.08, dy=-0.08)
        rect = FancyBboxPatch((box_x, y_center - h/2), box_w, h,
                              boxstyle="round,pad=0.18", facecolor=bg,
                              edgecolor=border, linewidth=2.0)
        ax.add_patch(rect)

        # Badge
        bx = box_x + 0.5
        by = y_center + h/2 - 0.35
        badge = plt.Circle((bx, by - 0.02), 0.28, facecolor=badge_c,
                            edgecolor='white', linewidth=2.0, zorder=5)
        ax.add_patch(badge)
        ax.text(bx, by - 0.02, str(idx + 1), fontsize=13, ha='center', va='center',
                color='white', fontweight='bold', zorder=6)

        ax.text(bx + 0.5, by - 0.02, title,
                fontsize=12, fontweight='bold', va='center', color='#154360')

        # Sub-boxes
        n = len(groups)
        margin = 0.6
        gap = 0.3
        total_w = box_w - 2 * margin - (n - 1) * gap
        sub_w = total_w / n

        for i, (gname, items) in enumerate(groups):
            x0 = box_x + margin + i * (sub_w + gap)
            inner_h = h - 1.1
            y0 = y_center - h/2 + 0.2

            add_shadow(ax, x0, y0, sub_w, inner_h, radius=0.1,
                       color='#00000008', dx=0.04, dy=-0.04)
            sub_rect = FancyBboxPatch((x0, y0), sub_w, inner_h,
                                      boxstyle="round,pad=0.1",
                                      facecolor='white',
                                      edgecolor=border, linewidth=1.2,
                                      alpha=0.92)
            ax.add_patch(sub_rect)

            cx = x0 + sub_w / 2
            # Group name
            ax.text(cx, y_center + h/2 - 0.92, gname,
                    fontsize=9.5, fontweight='bold', ha='center', va='top',
                    color='#1B4F72')
            # Separator line
            sep_y = y_center + h/2 - 1.15
            ax.plot([x0 + 0.15, x0 + sub_w - 0.15], [sep_y, sep_y],
                    color=border, lw=0.6, alpha=0.5)
            # Items
            item_text = '\n'.join(items)
            ax.text(cx, sep_y - 0.12, item_text,
                    fontsize=8.5, ha='center', va='top', color='#2C3E50',
                    linespacing=1.4)

    # Arrows between layers (left side, bold and visible)
    arrow_x = box_x - 0.5
    for i in range(len(layers) - 1):
        y_bot = layers[i][0] - layers[i][1] / 2
        y_top = layers[i + 1][0] + layers[i + 1][1] / 2
        # Draw a thick line + triangle arrowhead
        ax.plot([arrow_x, arrow_x], [y_bot, y_top],
                color='#1A5276', lw=3.0, solid_capstyle='round', zorder=3)
        # Small arrowhead
        head_h = 0.15
        ax.fill([arrow_x - 0.15, arrow_x + 0.15, arrow_x],
                [y_top + head_h, y_top + head_h, y_top],
                color='#1A5276', zorder=4)

    # External APIs
    ext_cx = 19.8
    ext_data = [
        (17.2, '微信开放平台', 'OAuth 2.0 登录', '#F39C12', '#D68910'),
        (13.8, 'TMDB API', '电影数据源', '#E74C3C', '#C0392B'),
    ]
    for ey, line1, line2, bg, border in ext_data:
        ew, eh = 2.8, 1.4
        add_shadow(ax, ext_cx - ew/2, ey - eh/2, ew, eh, radius=0.12,
                   color='#00000015', dx=0.06, dy=-0.06)
        rect = FancyBboxPatch((ext_cx - ew/2, ey - eh/2), ew, eh,
                              boxstyle="round,pad=0.1", facecolor=bg,
                              edgecolor=border, linewidth=1.5, alpha=0.92)
        ax.add_patch(rect)
        ax.text(ext_cx, ey + 0.2, line1, fontsize=10, ha='center', va='center',
                color='white', fontweight='bold')
        ax.text(ext_cx, ey - 0.25, line2, fontsize=8.5, ha='center', va='center',
                color='#FFFFFFCC')

    arrow_curve(ax, box_x + box_w, 18.0, ext_cx - 1.4, 17.2,
                color='#D68910', lw=1.8, style='-|>', linestyle='--',
                label='OAuth')
    arrow_curve(ax, box_x + box_w, 12.0, ext_cx - 1.4, 13.8,
                color='#C0392B', lw=1.8, style='-|>', linestyle='--',
                label='REST')

    # Scheduled tasks box
    st_x, st_y, st_w, st_h = 0.3, 3.5, 2.5, 3.0
    add_shadow(ax, st_x, st_y, st_w, st_h, radius=0.12,
               color='#00000012', dx=0.06, dy=-0.06)
    rect = FancyBboxPatch((st_x, st_y), st_w, st_h,
                          boxstyle="round,pad=0.1",
                          facecolor='#FEF9E7', edgecolor='#F39C12', linewidth=1.5)
    ax.add_patch(rect)
    ax.text(st_x + st_w/2, st_y + st_h - 0.3, '定时任务 Cron',
            fontsize=10, ha='center', va='top', fontweight='bold', color='#B7950B')
    ax.plot([st_x + 0.2, st_x + st_w - 0.2], [st_y + st_h - 0.6, st_y + st_h - 0.6],
            color='#F39C12', lw=0.6, alpha=0.5)
    ax.text(st_x + st_w/2, st_y + st_h - 0.75,
            '每日 02:00\n相似度计算\n\n每 6 小时\n热门电影刷新',
            fontsize=8.5, ha='center', va='top', color='#7D6608', linespacing=1.4)
    arrow_curve(ax, st_x + st_w, st_y + st_h/2,
                box_x, 5.0,
                color='#F39C12', lw=1.5, style='-|>', linestyle='--',
                label='触发')

    fig.tight_layout()
    path = os.path.join(OUT, '系统体系结构图.png')
    fig.savefig(path, dpi=180, bbox_inches='tight', facecolor='#FAFCFE')
    plt.close()
    print(f'Saved: {path}')


# ═══════════════════════════════════════════════════════════════════
#  Diagram 2: System Function Diagram (系统功能图)
# ═══════════════════════════════════════════════════════════════════
def draw_function():
    fig, ax = plt.subplots(figsize=(24, 18))
    ax.set_xlim(0, 24)
    ax.set_ylim(0, 18)
    ax.axis('off')
    fig.patch.set_facecolor('#FAFCFE')

    draw_title(ax, '电影推荐社区系统 — 系统功能图', 12, 17.2, fontsize=22)

    def draw_box(x, y, w, h, text, color, fontsize=9, textcolor='white',
                 shadow=True, border_color=None):
        if border_color is None:
            border_color = color
        if shadow:
            add_shadow(ax, x - w/2, y - h/2, w, h, radius=0.12,
                       color='#00000010', dx=0.04, dy=-0.04)
        rect = FancyBboxPatch((x - w/2, y - h/2), w, h,
                              boxstyle="round,pad=0.12", facecolor=color,
                              edgecolor=border_color, linewidth=1.5)
        ax.add_patch(rect)
        ax.text(x, y, text, fontsize=fontsize, ha='center', va='center',
                color=textcolor, fontweight='bold', linespacing=1.2)

    def connect_tree(x1, y1, x2, y2, color='#8899AA', lw=1.5, dashed=False):
        """Draw an orthogonal tree connector (vertical then horizontal)."""
        mid_y = (y1 + y2) / 2
        ls = '--' if dashed else '-'
        ax.plot([x1, x1], [y1, mid_y], color=color, lw=lw, ls=ls, zorder=0,
                solid_capstyle='round')
        ax.plot([x1, x2], [mid_y, mid_y], color=color, lw=lw, ls=ls, zorder=0,
                solid_capstyle='round')
        ax.plot([x2, x2], [mid_y, y2], color=color, lw=lw, ls=ls, zorder=0,
                solid_capstyle='round')

    # ── Root ──
    rx, ry = 12, 15.6
    draw_box(rx, ry, 6.0, 0.9, '电影推荐社区系统', '#1A5276', fontsize=16)

    # ── Level 1 modules ──
    l1_data = [
        ('用户管理',  2.4,  '#2980B9'),
        ('电影管理',  6.8,  '#27AE60'),
        ('互动功能',  12.0, '#E67E22'),
        ('推荐系统',  17.2, '#8E44AD'),
        ('后台管理',  21.6, '#C0392B'),
    ]
    l1_y = 13.5
    for name, x, color in l1_data:
        draw_box(x, l1_y, 3.0, 0.75, name, color, fontsize=12)
        connect_tree(x, ry - 0.45, x, l1_y + 0.375, color=color, lw=2.0)

    # ── Level 2 sub-functions ──
    l2_y_base = 11.5
    l2_gap = 0.85
    l2_h = 0.6
    l2_w = 2.4

    l2_groups = [
        (2.4,  '#5DADE2', '#2980B9', ['微信登录', '个人信息', '偏好设置']),
        (6.8,  '#58D68D', '#27AE60', ['电影浏览', '电影搜索', '电影详情', '类型分类', '热门电影']),
        (12.0, '#F0B27A', '#E67E22', ['电影评分', '收藏管理', '评论/回复', '点赞功能']),
        (17.2, '#BB8FCE', '#8E44AD', ['个性化推荐', '协同过滤', '热门推荐', '冷启动处理', '小众发现']),
        (21.6, '#E74C3C', '#C0392B', ['电影管理', '评论审核', 'TMDB同步', '推荐刷新']),
    ]

    for cx, color, border, funcs in l2_groups:
        for i, f in enumerate(funcs):
            y = l2_y_base - i * l2_gap
            tc = '#2c3e50' if color in ('#F0B27A',) else 'white'
            draw_box(cx, y, l2_w, l2_h, f, color, fontsize=9.5,
                     textcolor=tc, border_color=border)
            # Connect from L1 bottom to this box top
            connect_tree(cx, l1_y - 0.375, cx, y + l2_h/2, color=color, lw=1.3)

    # ── Level 3 details ──
    l3_y_base = 7.2
    l3_gap = 0.72
    l3_h = 0.52
    l3_w = 2.2

    l3_groups = [
        (6.8,  '#ABEBC6', '#27AE60', ['分页加载', '按类型筛选', '多维度排序'], 4),
        (12.0, '#FAD7A0', '#E67E22', ['1-10分评分', '收藏/取消收藏', '嵌套评论'], 3),
        (17.2, '#D2B4DE', '#8E44AD', ['基于用户协同过滤', '基于内容推荐', '混合推荐策略', 'Redis缓存加速'], 4),
    ]

    for cx, color, border, details, parent_idx in l3_groups:
        parent_bottom_y = l2_y_base - parent_idx * l2_gap - l2_h/2
        for i, f in enumerate(details):
            y = l3_y_base - i * l3_gap
            draw_box(cx, y, l3_w + 0.4, l3_h, f, color, fontsize=8.5,
                     textcolor='#2c3e50', border_color=border)
            connect_tree(cx, parent_bottom_y, cx, y + l3_h/2,
                         color=border, lw=1.0, dashed=True)

    fig.tight_layout()
    path = os.path.join(OUT, '系统功能图.png')
    fig.savefig(path, dpi=180, bbox_inches='tight', facecolor='#FAFCFE')
    plt.close()
    print(f'Saved: {path}')


# ═══════════════════════════════════════════════════════════════════
#  Diagram 3: Class Diagram (类图)
# ═══════════════════════════════════════════════════════════════════
def draw_class_diagram():
    fig, ax = plt.subplots(figsize=(24, 18))
    ax.set_xlim(0, 42)
    ax.set_ylim(0, 32)
    ax.axis('off')
    fig.patch.set_facecolor('#FAFCFE')

    draw_title(ax, '电影推荐社区系统 — 类图 (Class Diagram)', 21, 31.5, fontsize=24)

    def draw_class(x, y, w, name, attrs, methods, header_color='#3B7DD8',
                   stereotype=None):
        """Draw a UML class box with shadow. (x,y) is top-left corner."""
        line_h = 0.52
        attr_h = len(attrs) * line_h + 0.50
        meth_h = len(methods) * line_h + 0.50
        total_h = 0.90 + attr_h + meth_h

        # Shadow
        add_shadow(ax, x, y - total_h, w, total_h, radius=0.08,
                   color='#00000010', dx=0.05, dy=-0.05)

        # Header
        rect = FancyBboxPatch((x, y - 0.90), w, 0.90,
                              boxstyle="round,pad=0.03", facecolor=header_color,
                              edgecolor='#1a1a2e', linewidth=2.0)
        ax.add_patch(rect)
        if stereotype:
            ax.text(x + w/2, y - 0.38, stereotype, fontsize=13, ha='center',
                    va='center', color='#FFFFFFCC')
        label_y = y - 0.58 if stereotype else y - 0.45
        ax.text(x + w/2, label_y, name, fontsize=17, ha='center', va='center',
                color='white', fontweight='bold')

        # Attributes section
        rect2 = FancyBboxPatch((x, y - 0.90 - attr_h), w, attr_h,
                               boxstyle="square,pad=0.0", facecolor='#F8FAFC',
                               edgecolor='#1a1a2e', linewidth=1.5)
        ax.add_patch(rect2)
        for i, a in enumerate(attrs):
            ax.text(x + 0.25, y - 1.15 - i * line_h, a, fontsize=13,
                    va='top', color='#2c3e50', fontfamily='monospace')

        # Methods section
        rect3 = FancyBboxPatch((x, y - total_h), w, meth_h,
                               boxstyle="round,pad=0.03", facecolor='#FFFFFF',
                               edgecolor='#1a1a2e', linewidth=1.5)
        ax.add_patch(rect3)
        for i, m in enumerate(methods):
            ax.text(x + 0.25, y - 0.90 - attr_h - 0.32 - i * line_h, m,
                    fontsize=13, va='top', color='#1a5276', fontfamily='monospace')

        # Divider line
        ax.plot([x + 0.05, x + w - 0.05],
                [y - 0.65 - attr_h, y - 0.65 - attr_h],
                color='#bbb', lw=0.8)

        return total_h

    # ─── Data Model Classes (top section) ───
    model_y = 29.5
    model_h_map = {}

    # User model
    h = draw_class(0.5, model_y, 5.2, 'User (用户模型)', [
        '- id: uint',
        '- openid: string',
        '- nickname: string',
        '- avatar: string',
        '- gender: int',
        '- role: int',
        '- is_new: bool',
        '- status: int',
        '- last_login_at: time',
        '- created_at: time',
    ], [
        '+ TableName() string',
    ], '#2980B9', '«model»')
    model_h_map['User'] = (0.5, model_y, 3.4, h)

    # Movie model
    h = draw_class(4.4, model_y, 3.6, 'Movie (电影模型)', [
        '- id: uint',
        '- tmdb_id: int',
        '- title: string',
        '- original_title: string',
        '- overview: string',
        '- poster_path: string',
        '- release_date: string',
        '- runtime: int',
        '- vote_average: float',
        '- local_rating: float',
        '- favorite_count: int',
        '- comment_count: int',
        '- is_hot: bool',
        '- status: int',
    ], [
        '+ TableName() string',
    ], '#27AE60', '«model»')
    model_h_map['Movie'] = (6.5, model_y, 5.4, h)

    # Rating model
    h = draw_class(12.5, model_y, 5.0, 'Rating (评分模型)', [
        '- id: uint',
        '- user_id: uint  (FK)',
        '- movie_id: uint (FK)',
        '- score: float',
        '- created_at: time',
        '- updated_at: time',
    ], [
        '+ TableName() string',
    ], '#E67E22', '«model»')
    model_h_map['Rating'] = (12.5, model_y, 5.0, h)

    # Comment model
    h = draw_class(18.0, model_y, 5.2, 'Comment (评论模型)', [
        '- id: uint',
        '- user_id: uint  (FK)',
        '- movie_id: uint (FK)',
        '- parent_id: int',
        '- content: string',
        '- status: int',
        '- like_count: int',
        '- created_at: time',
    ], [
        '+ TableName() string',
    ], '#E74C3C', '«model»')
    model_h_map['Comment'] = (18.0, model_y, 5.2, h)

    # Favorite model
    h = draw_class(23.8, model_y, 4.8, 'Favorite (收藏模型)', [
        '- id: uint',
        '- user_id: uint  (FK)',
        '- movie_id: uint (FK)',
        '- created_at: time',
    ], [
        '+ TableName() string',
    ], '#8E44AD', '«model»')
    model_h_map['Favorite'] = (23.8, model_y, 4.8, h)

    # Genre model
    h = draw_class(29.2, model_y, 4.8, 'Genre (类型模型)', [
        '- id: uint',
        '- tmdb_id: int',
        '- name: string',
        '- name_en: string',
        '- icon: string',
        '- sort_order: int',
    ], [
        '+ TableName() string',
    ], '#16A085', '«model»')
    model_h_map['Genre'] = (29.2, model_y, 4.8, h)

    # Recommendation model
    h = draw_class(34.8, model_y, 5.2, 'Recommendation (推荐模型)', [
        '- id: uint',
        '- user_id: uint  (FK)',
        '- movie_id: uint (FK)',
        '- score: float',
        '- source: string',
        '- reason: string',
        '- computed_at: time',
    ], [
        '+ TableName() string',
    ], '#2C3E50', '«model»')
    model_h_map['Recommendation'] = (34.8, model_y, 5.2, h)

    # UserSimilarity model
    h = draw_class(34.8, model_y - 9.0, 5.2, 'UserSimilarity (相似度)', [
        '- id: uint',
        '- user_id: uint  (FK)',
        '- similar_user_id: uint (FK)',
        '- similarity: float',
        '- common_count: int',
        '- computed_at: time',
    ], [
        '+ TableName() string',
    ], '#34495E', '«model»')
    model_h_map['UserSimilarity'] = (34.8, model_y - 9.0, 5.2, h)

    # ─── Service Classes (middle section) ───
    svc_y = 16.0
    svc_w = 7.8

    draw_class(0.5, svc_y, svc_w, 'UserService', [
        '- userRepo: UserRepository',
        '- prefRepo: UserPreferenceRepo',
    ], [
        '+ Login(code string) (token, user)',
        '+ GetProfile(userID uint) Profile',
        '+ UpdateProfile(userID, data)',
        '+ SetPreferences(userID, genres)',
        '+ GetPreferences(userID) []Genre',
    ], '#2471A3', '«service»')

    draw_class(9.0, svc_y, svc_w, 'MovieService', [
        '- movieRepo: MovieRepository',
        '- genreRepo: GenreRepository',
        '- tmdbClient: TMDBClient',
    ], [
        '+ GetMovieList(filters) []Movie',
        '+ GetMovieDetail(id) Movie',
        '+ SearchTMDB(query) []Result',
        '+ ImportFromTMDB(tmdbID)',
        '+ SyncPopularMovies(pages)',
        '+ SyncGenres()',
    ], '#1E8449', '«service»')

    draw_class(17.5, svc_y, svc_w, 'InteractionService', [
        '- ratingRepo: RatingRepo',
        '- favoriteRepo: FavoriteRepo',
        '- commentRepo: CommentRepo',
    ], [
        '+ RateMovie(userID, movieID, score)',
        '+ ToggleFavorite(userID, movieID)',
        '+ CreateComment(userID, data)',
        '+ GetMovieComments(movieID) []Comment',
        '+ DeleteComment(userID, commentID)',
    ], '#CA6F1E', '«service»')

    draw_class(26.0, svc_y, svc_w + 1.0, 'RecommendationService', [
        '- recRepo: RecommendationRepo',
        '- ratingRepo: RatingRepo',
        '- redis: RedisClient',
    ], [
        '+ GetRecommendations(userID)',
        '+ ComputeAllSimilarities()',
        '+ GenerateRecommendations(userID)',
        '+ GenerateAllRecommendations()',
        '- cosineSimilarity(a, b) float',
        '- hybridScore(cf, hot, niche)',
    ], '#6C3483', '«service»')

    # ─── Controller Classes (bottom section) ───
    ctrl_y = 6.5
    ctrl_w = 9.2

    draw_class(0.5, ctrl_y, ctrl_w, 'UserController', [
        '- userService: UserService',
    ], [
        '+ Login(ctx *gin.Context)',
        '+ GetProfile(ctx)',
        '+ UpdateProfile(ctx)',
        '+ SetPreferences(ctx)',
        '+ GetPreferences(ctx)',
    ], '#1B4F72', '«controller»')

    draw_class(11.0, ctrl_y, ctrl_w, 'MovieController', [
        '- movieService: MovieService',
    ], [
        '+ GetMovieList(ctx)',
        '+ GetMovieDetail(ctx)',
        '+ GetGenres(ctx)',
        '+ GetHotMovies(ctx)',
        '+ AdminCreateMovie(ctx)',
        '+ AdminImportTMDB(ctx)',
        '+ AdminSyncPopular(ctx)',
    ], '#0E6655', '«controller»')

    draw_class(21.5, ctrl_y, ctrl_w, 'InteractionController', [
        '- interactionSvc: InteractionService',
    ], [
        '+ RateMovie(ctx)',
        '+ ToggleFavorite(ctx)',
        '+ CreateComment(ctx)',
        '+ GetMovieComments(ctx)',
        '+ DeleteComment(ctx)',
        '+ AdminGetComments(ctx)',
    ], '#784212', '«controller»')

    draw_class(32.0, ctrl_y, ctrl_w, 'RecommendationController', [
        '- recService: RecommendationService',
    ], [
        '+ GetRecommendations(ctx)',
        '+ RefreshRecommendations(ctx)',
    ], '#4A235A', '«controller»')

    # ─── TMDB Client (utility) ───
    draw_class(34.5, svc_y - 9.0, 5.2, 'TMDBClient', [
        '- apiKey: string',
        '- baseURL: string',
        '- httpClient: http.Client',
    ], [
        '+ GetGenreList() []Genre',
        '+ SearchMovies(q, page)',
        '+ GetMovieDetail(id)',
        '+ GetPopularMovies(page)',
        '+ GetImageURL(path)',
    ], '#7D3C98', '«client»')

    # ─── Relationships ───
    # Controller → Service (dependency)
    for cx, sx in [(0.5 + ctrl_w/2, 0.5 + svc_w/2),
                   (11.0 + ctrl_w/2, 9.0 + svc_w/2),
                   (21.5 + ctrl_w/2, 17.5 + svc_w/2),
                   (32.0 + ctrl_w/2, 26.0 + svc_w/2)]:
        arrow_curve(ax, cx, ctrl_y - 1.0, sx, svc_y - 6.0,
                    color='#8899AA', lw=1.8, style='-|>', label='依赖')

    # Service → Model associations
    arrow_curve(ax, 0.5 + svc_w/2, svc_y - 5.0, 0.5 + 2.6, model_y - h,
                color='#2980B9', lw=1.8, style='-|>')
    arrow_curve(ax, 9.0 + svc_w/2, svc_y - 5.2, 6.5 + 2.7, model_y - h,
                color='#27AE60', lw=1.8, style='-|>')
    arrow_curve(ax, 17.5 + svc_w/2, svc_y - 5.0, 12.5 + 2.5, model_y - h,
                color='#E67E22', lw=1.8, style='-|>')
    arrow_curve(ax, 26.0 + (svc_w+1.0)/2, svc_y - 5.2, 34.8 + 2.6, model_y - h,
                color='#6C3483', lw=1.8, style='-|>')

    # Model relationships
    arrow_curve(ax, 5.8, model_y - 2.5, 12.5, model_y - 2.5,
                color='#5D6D7E', lw=1.8, style='-', label='1:N 评分')
    arrow_curve(ax, 5.8, model_y - 5.0, 23.8, model_y - 2.5,
                color='#5D6D7E', lw=1.8, style='-', label='1:N 收藏')
    arrow_curve(ax, 5.8, model_y - 3.5, 18.0, model_y - 3.5,
                color='#5D6D7E', lw=1.8, style='-', label='1:N 评论')
    arrow_curve(ax, 11.8, model_y - 2.5, 12.5, model_y - 4.5,
                color='#5D6D7E', lw=1.8, style='-', label='1:N')
    arrow_curve(ax, 11.8, model_y - 5.5, 29.2, model_y - 4.5,
                color='#16A085', lw=1.8, style='-', label='N:M 类型')

    fig.tight_layout()
    path = os.path.join(OUT, '类图.png')
    fig.savefig(path, dpi=200, facecolor='#FAFCFE')
    plt.close()
    print(f'Saved: {path}')


# ═══════════════════════════════════════════════════════════════════
#  Diagram 4: Database ER Diagram (数据库ER图)
# ═══════════════════════════════════════════════════════════════════
def draw_er_diagram():
    """Database ER diagram for 数据库设计说明书 section 2.1."""
    fig, ax = plt.subplots(figsize=(28, 24))
    ax.set_xlim(0, 28)
    ax.set_ylim(0, 24)
    ax.axis('off')
    fig.patch.set_facecolor('#FAFCFE')

    draw_title(ax, '电影推荐社区 — 数据库ER图 (总模型图)', 14, 23.3, fontsize=22)

    entity_boxes = {}

    def draw_entity(cx, cy, w, name, name_cn, fields, color='#3B7DD8'):
        line_h = 0.28
        header_h = 0.55
        cn_h = 0.22
        fields_h = len(fields) * line_h + 0.12
        total_h = header_h + cn_h + fields_h

        x0 = cx - w / 2
        y_top = cy + total_h / 2
        y_bot = cy - total_h / 2

        add_shadow(ax, x0, y_bot, w, total_h, radius=0.08,
                   color='#00000010', dx=0.04, dy=-0.04)

        body = FancyBboxPatch((x0, y_bot), w, total_h,
                              boxstyle="round,pad=0.06",
                              facecolor='#FDFEFE', edgecolor='#2C3E50',
                              linewidth=1.3)
        ax.add_patch(body)

        hdr = FancyBboxPatch((x0 + 0.02, y_top - header_h), w - 0.04, header_h,
                             boxstyle="round,pad=0.04",
                             facecolor=color, edgecolor='none')
        ax.add_patch(hdr)
        ax.text(cx, y_top - header_h / 2, name,
                fontsize=9.5, ha='center', va='center',
                color='white', fontweight='bold')

        ax.text(cx, y_top - header_h - cn_h / 2, name_cn,
                fontsize=7, ha='center', va='center',
                color='#666', style='italic')

        sep_y = y_top - header_h - cn_h
        ax.plot([x0 + 0.1, x0 + w - 0.1], [sep_y, sep_y],
                color='#BDC3C7', lw=0.7)

        for i, (fname, ftype, marker) in enumerate(fields):
            fy = sep_y - 0.16 - i * line_h
            if marker == 'PK':
                ax.text(x0 + 0.10, fy, 'PK', fontsize=5.5, va='top',
                        color='#E74C3C', fontweight='bold', fontfamily='monospace')
                ax.text(x0 + 0.48, fy, fname, fontsize=6.5, va='top',
                        color='#2C3E50', fontfamily='monospace')
            elif marker == 'FK':
                ax.text(x0 + 0.10, fy, 'FK', fontsize=5.5, va='top',
                        color='#2980B9', fontweight='bold', fontfamily='monospace')
                ax.text(x0 + 0.48, fy, fname, fontsize=6.5, va='top',
                        color='#2C3E50', fontfamily='monospace')
            else:
                ax.text(x0 + 0.48, fy, fname, fontsize=6.5, va='top',
                        color='#2C3E50', fontfamily='monospace')
            ax.text(x0 + w - 0.10, fy, ftype, fontsize=6, va='top',
                    ha='right', color='#95A5A6', fontfamily='monospace')

        entity_boxes[name] = {
            'cx': cx, 'cy': cy, 'w': w, 'h': total_h,
            'left': x0, 'right': x0 + w,
            'top': y_top, 'bottom': y_bot,
        }

    def draw_rel(x1, y1, x2, y2, label='', color='#5D6D7E', lw=1.3, style='-'):
        ax.plot([x1, x2], [y1, y2], color=color, lw=lw, ls=style, zorder=0)
        if label:
            mx, my = (x1 + x2) / 2, (y1 + y2) / 2
            ax.text(mx, my + 0.12, label, fontsize=6.5, ha='center',
                    color=color, fontweight='bold',
                    bbox=dict(boxstyle='round,pad=0.1', fc='white', ec='none', alpha=0.85))

    # ─── Column 1: User-side entities ───
    draw_entity(4.5, 14, 3.8, 'users', '用户表', [
        ('id', 'BIGINT', 'PK'),
        ('openid', 'VARCHAR(64)', ''),
        ('nickname', 'VARCHAR(64)', ''),
        ('gender', 'TINYINT', ''),
        ('role', 'TINYINT', ''),
        ('is_new', 'TINYINT', ''),
        ('status', 'TINYINT', ''),
    ], '#2980B9')

    draw_entity(4.5, 20, 3.6, 'user_preferences', '用户偏好表', [
        ('id', 'BIGINT', 'PK'),
        ('user_id', 'BIGINT', 'FK'),
        ('genre_id', 'INT', 'FK'),
        ('weight', 'DECIMAL(3,2)', ''),
    ], '#1ABC9C')

    draw_entity(4.5, 5.5, 3.6, 'user_similarities', '用户相似度表', [
        ('id', 'BIGINT', 'PK'),
        ('user_id', 'BIGINT', 'FK'),
        ('similar_user_id', 'BIGINT', 'FK'),
        ('similarity', 'DECIMAL(6,5)', ''),
        ('common_count', 'INT', ''),
        ('computed_at', 'DATETIME', ''),
    ], '#8E44AD')

    # ─── Column 2: Interaction / Recommendation entities ───
    draw_entity(14, 18, 3.4, 'ratings', '用户评分表', [
        ('id', 'BIGINT', 'PK'),
        ('user_id', 'BIGINT', 'FK'),
        ('movie_id', 'BIGINT', 'FK'),
        ('score', 'DECIMAL(2,1)', ''),
        ('created_at', 'DATETIME', ''),
        ('updated_at', 'DATETIME', ''),
    ], '#E67E22')

    draw_entity(14, 14, 3.4, 'favorites', '用户收藏表', [
        ('id', 'BIGINT', 'PK'),
        ('user_id', 'BIGINT', 'FK'),
        ('movie_id', 'BIGINT', 'FK'),
        ('created_at', 'DATETIME', ''),
    ], '#E74C3C')

    draw_entity(14, 9.5, 3.4, 'comments', '评论表', [
        ('id', 'BIGINT', 'PK'),
        ('user_id', 'BIGINT', 'FK'),
        ('movie_id', 'BIGINT', 'FK'),
        ('content', 'TEXT', ''),
        ('parent_id', 'BIGINT', 'FK'),
        ('like_count', 'INT', ''),
        ('status', 'TINYINT', ''),
    ], '#D35400')

    draw_entity(14, 4.5, 3.4, 'recommendations', '推荐结果缓存表', [
        ('id', 'BIGINT', 'PK'),
        ('user_id', 'BIGINT', 'FK'),
        ('movie_id', 'BIGINT', 'FK'),
        ('score', 'DECIMAL(8,5)', ''),
        ('reason', 'VARCHAR(256)', ''),
        ('source', 'VARCHAR(32)', ''),
        ('computed_at', 'DATETIME', ''),
    ], '#2C3E50')

    # ─── Column 3: Movie-side entities ───
    draw_entity(23.5, 14, 3.6, 'movies', '电影表', [
        ('id', 'BIGINT', 'PK'),
        ('tmdb_id', 'INT', ''),
        ('title', 'VARCHAR(256)', ''),
        ('overview', 'TEXT', ''),
        ('poster_path', 'VARCHAR(512)', ''),
        ('release_date', 'DATE', ''),
        ('local_rating', 'DECIMAL(3,1)', ''),
        ('is_hot', 'TINYINT', ''),
        ('status', 'TINYINT', ''),
    ], '#27AE60')

    draw_entity(23.5, 20.5, 3.4, 'genres', '电影类型表', [
        ('id', 'INT', 'PK'),
        ('tmdb_id', 'INT', ''),
        ('name', 'VARCHAR(32)', ''),
        ('name_en', 'VARCHAR(64)', ''),
    ], '#16A085')

    draw_entity(23.5, 7, 3.4, 'movie_genres', '电影-类型关联表', [
        ('id', 'BIGINT', 'PK'),
        ('movie_id', 'BIGINT', 'FK'),
        ('genre_id', 'INT', 'FK'),
    ], '#1E8449')

    # ─── Relationship lines ───
    u  = entity_boxes['users']
    up = entity_boxes['user_preferences']
    us = entity_boxes['user_similarities']
    r  = entity_boxes['ratings']
    f  = entity_boxes['favorites']
    c  = entity_boxes['comments']
    rc = entity_boxes['recommendations']
    m  = entity_boxes['movies']
    g  = entity_boxes['genres']
    mg = entity_boxes['movie_genres']

    # users vertical connections
    draw_rel(u['cx'], u['top'], up['cx'], up['bottom'], '1:N', '#1ABC9C', 1.5)
    draw_rel(u['cx'], u['bottom'], us['cx'], us['top'], '1:N', '#8E44AD', 1.5)

    # users → middle tables (from right edge, spread vertically)
    draw_rel(u['right'], u['cy'] + 0.7, r['left'],  r['cy'], '1:N', '#E67E22', 1.3)
    draw_rel(u['right'], u['cy'] + 0.1, f['left'],  f['cy'], '1:N', '#E74C3C', 1.3)
    draw_rel(u['right'], u['cy'] - 0.5, c['left'],  c['cy'], '1:N', '#D35400', 1.3)
    draw_rel(u['right'], u['cy'] - 1.1, rc['left'], rc['cy'], '1:N', '#2C3E50', 1.3)

    # movies → middle tables (from left edge, spread vertically)
    draw_rel(m['left'], m['cy'] + 0.7, r['right'],  r['cy'], '1:N', '#E67E22', 1.3)
    draw_rel(m['left'], m['cy'] + 0.1, f['right'],  f['cy'], '1:N', '#E74C3C', 1.3)
    draw_rel(m['left'], m['cy'] - 0.5, c['right'],  c['cy'], '1:N', '#D35400', 1.3)
    draw_rel(m['left'], m['cy'] - 1.1, rc['right'], rc['cy'], '1:N', '#2C3E50', 1.3)

    # movies → movie_genres, genres → movie_genres (vertical, offset x)
    draw_rel(m['cx'] - 0.5, m['bottom'], mg['cx'] - 0.5, mg['top'],
             '1:N', '#1E8449', 1.3)
    draw_rel(g['cx'] + 0.5, g['bottom'], mg['cx'] + 0.5, mg['top'],
             '1:N', '#16A085', 1.3)

    # genres → user_preferences (horizontal across top)
    draw_rel(g['left'], g['cy'], up['right'], up['cy'], '1:N', '#1ABC9C', 1.3)

    # comments self-reference (parent_id loop)
    ax.annotate('', xy=(c['left'] - 0.15, c['cy'] - 0.6),
                xytext=(c['left'], c['cy'] - 0.1),
                arrowprops=dict(arrowstyle='-|>', color='#D35400', lw=1.2,
                                connectionstyle='arc3,rad=-0.3'))
    ax.text(c['left'] - 0.7, c['cy'] - 0.35, '自引用', fontsize=6,
            ha='center', color='#D35400',
            bbox=dict(boxstyle='round,pad=0.1', fc='white', ec='none', alpha=0.8))

    fig.tight_layout()
    path = os.path.join(OUT, '数据库ER图.png')
    fig.savefig(path, dpi=180, bbox_inches='tight', facecolor='#FAFCFE')
    plt.close()
    print(f'Saved: {path}')


# ═══════════════════════════════════════════════════════════════════
#  Diagram 5: Use Case Diagram (用例图)
# ═══════════════════════════════════════════════════════════════════
def draw_use_case_diagram():
    """Use case diagram for 需求规格说明书."""
    fig, ax = plt.subplots(figsize=(26, 20))
    ax.set_xlim(0, 26)
    ax.set_ylim(0, 20)
    ax.axis('off')
    fig.patch.set_facecolor('#FAFCFE')

    draw_title(ax, '电影推荐社区系统 — 用例图 (Use Case Diagram)', 13, 19.3, fontsize=22)

    # System boundary
    boundary = FancyBboxPatch((4.5, 1.0), 17.5, 17.0,
                              boxstyle="round,pad=0.15",
                              facecolor='#F8FAFC', edgecolor='#2C3E50',
                              linewidth=2.0, linestyle='--')
    ax.add_patch(boundary)
    ax.text(13, 17.8, '电影推荐社区系统', fontsize=13, ha='center',
            fontweight='bold', color='#2C3E50')

    # ─── Helper: draw stick-figure actor ───
    def draw_actor(x, y, name, scale=1.1):
        s = scale
        head = plt.Circle((x, y + 0.8 * s), 0.22 * s, facecolor='#FDFEFE',
                           edgecolor='#2C3E50', linewidth=1.8, zorder=5)
        ax.add_patch(head)
        ax.plot([x, x], [y + 0.58 * s, y - 0.05 * s],
                color='#2C3E50', lw=1.8, zorder=5)
        ax.plot([x - 0.3 * s, x + 0.3 * s], [y + 0.35 * s, y + 0.35 * s],
                color='#2C3E50', lw=1.8, zorder=5)
        ax.plot([x, x - 0.25 * s], [y - 0.05 * s, y - 0.45 * s],
                color='#2C3E50', lw=1.8, zorder=5)
        ax.plot([x, x + 0.25 * s], [y - 0.05 * s, y - 0.45 * s],
                color='#2C3E50', lw=1.8, zorder=5)
        ax.text(x, y - 0.65 * s, name, fontsize=10, ha='center', va='top',
                fontweight='bold', color='#2C3E50')

    # ─── Helper: draw use-case ellipse ───
    def draw_uc(cx, cy, text, color='#3498DB', w=2.6, h=0.72):
        ellipse = mpatches.Ellipse((cx, cy), w, h, facecolor=color,
                                   edgecolor='#2C3E50', linewidth=1.0,
                                   alpha=0.88, zorder=3)
        ax.add_patch(ellipse)
        ax.text(cx, cy, text, fontsize=8.5, ha='center', va='center',
                color='white', fontweight='bold', zorder=4)

    # ─── Helper: connect actor to use case ───
    def connect(actor_x, actor_y, uc_cx, uc_cy, color='#8899AA', lw=0.8):
        ax.plot([actor_x, uc_cx], [actor_y, uc_cy],
                color=color, lw=lw, zorder=1, alpha=0.7)

    # ─── Actors ───
    guest_x, guest_y = 2.2, 14.5
    user_x, user_y = 2.2, 7.5
    admin_x, admin_y = 24.8, 4.0

    draw_actor(guest_x, guest_y, '游客')
    draw_actor(user_x, user_y, '普通用户')
    draw_actor(admin_x, admin_y, '管理员')

    # ─── Use Cases ───
    # Row 1 — 认证 (y ≈ 16)
    draw_uc(8.5, 16.2, '微信登录', '#2980B9')
    draw_uc(15, 16.2, '偏好设置', '#2980B9')

    # Row 2 — 电影浏览 (y ≈ 13.5)
    draw_uc(8.5, 13.8, '电影列表', '#27AE60')
    draw_uc(14.5, 13.8, '电影详情', '#27AE60')
    draw_uc(20.5, 13.8, '搜索筛选', '#27AE60')

    # Row 3 — 互动功能 (y ≈ 11)
    draw_uc(8.5, 11.2, '电影评分', '#E67E22')
    draw_uc(14, 11.2, '电影收藏', '#E67E22')
    draw_uc(19.5, 11.2, '评论互动', '#E67E22')

    # Row 4 — 推荐系统 (y ≈ 8.5)
    draw_uc(8.5, 8.6, '个性化推荐', '#8E44AD')
    draw_uc(14.5, 8.6, '相似用户', '#8E44AD')

    # Row 5 — 个人中心 (y ≈ 6)
    draw_uc(8.5, 6, '我的收藏', '#16A085')
    draw_uc(14, 6, '我的评分', '#16A085')
    draw_uc(19.5, 6, '修改偏好', '#16A085')

    # Row 6 — 管理员 (y ≈ 3.5)
    draw_uc(13, 3.5, '电影管理', '#C0392B')
    draw_uc(18.5, 3.5, 'TMDB同步', '#C0392B')

    # Row 7 — 管理员 (y ≈ 1.8)
    draw_uc(13, 1.8, '评论审核', '#C0392B')
    draw_uc(18.5, 1.8, '数据统计', '#C0392B')

    # ─── Connections ───
    gx, gy = guest_x + 0.35, guest_y
    # 游客 → 微信登录, 电影列表, 电影详情
    connect(gx, gy, 8.5, 16.2, '#2980B9')
    connect(gx, gy, 8.5, 13.8, '#27AE60')
    connect(gx, gy, 14.5, 13.8, '#27AE60')

    ux, uy = user_x + 0.35, user_y
    # 普通用户 → 偏好设置, 评分, 收藏, 评论, 推荐, 相似用户, 个人中心
    connect(ux, uy, 15, 16.2, '#2980B9')
    connect(ux, uy, 8.5, 11.2, '#E67E22')
    connect(ux, uy, 14, 11.2, '#E67E22')
    connect(ux, uy, 19.5, 11.2, '#E67E22')
    connect(ux, uy, 8.5, 8.6, '#8E44AD')
    connect(ux, uy, 14.5, 8.6, '#8E44AD')
    connect(ux, uy, 8.5, 6, '#16A085')
    connect(ux, uy, 14, 6, '#16A085')
    connect(ux, uy, 19.5, 6, '#16A085')

    adx, ady = admin_x - 0.35, admin_y
    # 管理员 → admin use cases
    connect(adx, ady, 13, 3.5, '#C0392B')
    connect(adx, ady, 18.5, 3.5, '#C0392B')
    connect(adx, ady, 13, 1.8, '#C0392B')
    connect(adx, ady, 18.5, 1.8, '#C0392B')

    # Generalization: 管理员 → 普通用户 (dashed, bottom route)
    ax.annotate('', xy=(user_x, user_y - 1.2), xytext=(admin_x, admin_y - 1.2),
                arrowprops=dict(arrowstyle='-|>', color='#2C3E50',
                                lw=1.8, linestyle='--'))
    ax.plot([admin_x, admin_x], [admin_y - 0.5, admin_y - 1.2],
            color='#2C3E50', lw=1.8, ls='--')
    ax.plot([user_x, user_x], [user_y - 0.5, user_y - 1.2],
            color='#2C3E50', lw=1.8, ls='--')
    ax.text(13, 0.5, '<<generalization>>', fontsize=8, ha='center',
            color='#2C3E50', style='italic',
            bbox=dict(boxstyle='round,pad=0.12', fc='white', ec='#ccc', alpha=0.9))

    # Module group labels
    group_labels = [
        (21.5, 16.2, '用户认证', '#2980B9'),
        (21.5, 13.8, '电影浏览', '#27AE60'),
        (21.5, 11.2, '互动功能', '#E67E22'),
        (21.5, 8.6, '推荐系统', '#8E44AD'),
        (21.5, 6.0, '个人中心', '#16A085'),
        (21.5, 2.7, '管理功能', '#C0392B'),
    ]
    for lx, ly, ltxt, lc in group_labels:
        ax.text(lx, ly, ltxt, fontsize=7.5, ha='center', va='center',
                color=lc, fontweight='bold', alpha=0.6,
                bbox=dict(boxstyle='round,pad=0.15', fc='#FAFCFE',
                          ec=lc, linewidth=0.8, alpha=0.5))

    fig.tight_layout()
    path = os.path.join(OUT, '用例图.png')
    fig.savefig(path, dpi=180, bbox_inches='tight', facecolor='#FAFCFE')
    plt.close()
    print(f'Saved: {path}')


# ─── Run all ───
if __name__ == '__main__':
    print('Generating diagrams...')
    draw_architecture()
    draw_function()
    draw_class_diagram()
    draw_er_diagram()
    draw_use_case_diagram()
    print('All done!')
