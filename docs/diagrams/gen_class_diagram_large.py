# -*- coding: utf-8 -*-
"""Generate a large-font class diagram for movie-app project."""
import matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
from matplotlib.patches import FancyBboxPatch
import numpy as np
import os

OUT = os.path.dirname(os.path.abspath(__file__))

plt.rcParams['font.sans-serif'] = ['Microsoft YaHei', 'SimHei', 'DejaVu Sans']
plt.rcParams['axes.unicode_minus'] = False

# ─── Shared helpers ────────────────────────────────────────────────
def add_shadow(ax, x, y, w, h, radius=0.15, color='#00000012', dx=0.08, dy=-0.08):
    shadow = FancyBboxPatch((x + dx, y + dy), w, h,
                            boxstyle=f"round,pad={radius}",
                            facecolor=color, edgecolor='none', zorder=0)
    ax.add_patch(shadow)


def arrow_curve(ax, x1, y1, x2, y2, color='#888', lw=2.0, style='-|>',
                label='', fontsize=12):
    ax.annotate('', xy=(x2, y2), xytext=(x1, y1),
                arrowprops=dict(arrowstyle=style, color=color, lw=lw,
                                connectionstyle='arc3,rad=0.06',
                                mutation_scale=16))
    if label:
        mx, my = (x1 + x2) / 2, (y1 + y2) / 2
        ax.text(mx, my + 0.35, label, fontsize=fontsize, ha='center',
                color='#555', style='italic',
                bbox=dict(boxstyle='round,pad=0.2', fc='white', ec='none', alpha=0.85))


# ═══════════════════════════════════════════════════════════════════
#  Main drawing
# ═══════════════════════════════════════════════════════════════════
def draw_class_diagram_large():
    # Key: figsize is the physical size in inches; fonts are in points (1/72 inch).
    # Smaller figsize + same fonts = proportionally larger text in the image.
    fig, ax = plt.subplots(figsize=(20, 16))
    ax.set_xlim(0, 36)
    ax.set_ylim(0, 28)
    ax.axis('off')
    fig.patch.set_facecolor('#FAFCFE')

    # Title
    ax.text(18, 27.3, '电影推荐社区系统 — 类图 (Class Diagram)',
            fontsize=26, ha='center', va='center',
            fontweight='bold', color='#1a1a2e')
    ax.plot([6, 30], [26.8, 26.8], color='#4A90D9', lw=3, solid_capstyle='round')

    # ─── draw_class helper ─────────────────────────────────────────
    NAME_FS = 18       # class name font size
    STEREO_FS = 13     # stereotype font size
    BODY_FS = 15       # attribute / method font size
    LINE_H = 0.56      # line height in data coords
    HEADER_H = 1.05    # header height
    PAD_ATTR = 0.55    # padding inside attr section
    PAD_METH = 0.55    # padding inside meth section
    LABEL_FS = 11      # arrow label font size

    def draw_class(x, y, w, name, attrs, methods,
                   header_color='#3B7DD8', stereotype=None):
        attr_h = len(attrs) * LINE_H + PAD_ATTR
        meth_h = len(methods) * LINE_H + PAD_METH
        total_h = HEADER_H + attr_h + meth_h

        add_shadow(ax, x, y - total_h, w, total_h, radius=0.10,
                   color='#00000010', dx=0.06, dy=-0.06)

        # Header
        rect = FancyBboxPatch((x, y - HEADER_H), w, HEADER_H,
                              boxstyle="round,pad=0.04", facecolor=header_color,
                              edgecolor='#1a1a2e', linewidth=2.2)
        ax.add_patch(rect)
        if stereotype:
            ax.text(x + w/2, y - HEADER_H * 0.35, stereotype,
                    fontsize=STEREO_FS, ha='center', va='center',
                    color='#FFFFFFCC')
        name_y = y - HEADER_H * 0.68 if stereotype else y - HEADER_H * 0.50
        ax.text(x + w/2, name_y, name,
                fontsize=NAME_FS, ha='center', va='center',
                color='white', fontweight='bold')

        # Attributes section
        rect2 = FancyBboxPatch((x, y - HEADER_H - attr_h), w, attr_h,
                               boxstyle="square,pad=0.0", facecolor='#F8FAFC',
                               edgecolor='#1a1a2e', linewidth=1.5)
        ax.add_patch(rect2)
        for i, a in enumerate(attrs):
            ax.text(x + 0.28, y - HEADER_H - 0.32 - i * LINE_H, a,
                    fontsize=BODY_FS, va='top', color='#2c3e50',
                    fontfamily='monospace')

        # Methods section
        rect3 = FancyBboxPatch((x, y - total_h), w, meth_h,
                               boxstyle="round,pad=0.04", facecolor='#FFFFFF',
                               edgecolor='#1a1a2e', linewidth=1.5)
        ax.add_patch(rect3)
        for i, m in enumerate(methods):
            ax.text(x + 0.28, y - HEADER_H - attr_h - 0.32 - i * LINE_H, m,
                    fontsize=BODY_FS, va='top', color='#1a5276',
                    fontfamily='monospace')

        # Divider
        div_y = y - HEADER_H - attr_h
        ax.plot([x + 0.08, x + w - 0.08], [div_y, div_y],
                color='#bbb', lw=1.0)

        return total_h

    # ═══════════════════════════════════════════════════════════════
    #  Layout — Model classes in 2 rows × 4 cols
    # ═══════════════════════════════════════════════════════════════
    COL_W = 8.2       # each column width
    COL_GAP = 0.6     # gap between columns
    ROW1_Y = 26.0     # top of first model row
    ROW2_Y = 15.8     # top of second model row (models + TMDBClient)

    col_x = [0.4, 0.4 + COL_W + COL_GAP, 0.4 + 2*(COL_W + COL_GAP), 0.4 + 3*(COL_W + COL_GAP)]
    # = [0.4, 9.2, 18.0, 26.8]

    # ── Row 1: User, Movie, Rating, Comment ──
    draw_class(col_x[0], ROW1_Y, COL_W, 'User (用户模型)', [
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
    ], '#2980B9')

    draw_class(col_x[1], ROW1_Y, COL_W, 'Movie (电影模型)', [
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
    ], '#27AE60')

    draw_class(col_x[2], ROW1_Y, COL_W, 'Rating (评分模型)', [
        '- id: uint',
        '- user_id: uint  (FK)',
        '- movie_id: uint (FK)',
        '- score: float',
        '- created_at: time',
        '- updated_at: time',
    ], [
        '+ TableName() string',
    ], '#E67E22')

    draw_class(col_x[3], ROW1_Y, COL_W, 'Comment (评论模型)', [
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
    ], '#E74C3C')

    # ── Row 2: Favorite, Genre, Recommendation, UserSimilarity ──
    draw_class(col_x[0], ROW2_Y, COL_W, 'Favorite (收藏模型)', [
        '- id: uint',
        '- user_id: uint  (FK)',
        '- movie_id: uint (FK)',
        '- created_at: time',
    ], [
        '+ TableName() string',
    ], '#8E44AD')

    draw_class(col_x[1], ROW2_Y, COL_W, 'Genre (类型模型)', [
        '- id: uint',
        '- tmdb_id: int',
        '- name: string',
        '- name_en: string',
        '- icon: string',
        '- sort_order: int',
    ], [
        '+ TableName() string',
    ], '#16A085')

    draw_class(col_x[2], ROW2_Y, COL_W, 'Recommendation (推荐模型)', [
        '- id: uint',
        '- user_id: uint  (FK)',
        '- movie_id: uint (FK)',
        '- score: float',
        '- source: string',
        '- reason: string',
        '- computed_at: time',
    ], [
        '+ TableName() string',
    ], '#2C3E50')

    h_sim = draw_class(col_x[3], ROW2_Y, COL_W, 'UserSimilarity (相似度)', [
        '- id: uint',
        '- user_id: uint  (FK)',
        '- similar_user_id: uint (FK)',
        '- similarity: float',
        '- common_count: int',
        '- computed_at: time',
    ], [
        '+ TableName() string',
    ], '#34495E')

    # ═══════════════════════════════════════════════════════════════
    #  Service classes — one row, 4 boxes
    # ═══════════════════════════════════════════════════════════════
    SVC_Y = 10.5
    SVC_W = 8.4

    svc_col_x = [0.4, 9.4, 18.4, 27.4]

    draw_class(svc_col_x[0], SVC_Y, SVC_W, 'UserService', [
        '- userRepo: UserRepository',
        '- prefRepo: PreferenceRepo',
    ], [
        '+ Login(code) (token, user)',
        '+ GetProfile(uid) Profile',
        '+ UpdateProfile(uid, data)',
        '+ SetPreferences(uid, genres)',
        '+ GetPreferences(uid) []Genre',
    ], '#2471A3')

    draw_class(svc_col_x[1], SVC_Y, SVC_W, 'MovieService', [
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
    ], '#1E8449')

    draw_class(svc_col_x[2], SVC_Y, SVC_W, 'InteractionService', [
        '- ratingRepo: RatingRepo',
        '- favoriteRepo: FavoriteRepo',
        '- commentRepo: CommentRepo',
    ], [
        '+ RateMovie(uid, mid, score)',
        '+ ToggleFavorite(uid, mid)',
        '+ CreateComment(uid, data)',
        '+ GetMovieComments(mid)',
        '+ DeleteComment(uid, cid)',
    ], '#CA6F1E')

    draw_class(svc_col_x[3], SVC_Y, SVC_W, 'RecommendationService', [
        '- recRepo: RecommendationRepo',
        '- ratingRepo: RatingRepo',
        '- redis: RedisClient',
    ], [
        '+ GetRecommendations(uid)',
        '+ ComputeAllSimilarities()',
        '+ GenerateRecommendations()',
        '+ GenerateAll()',
        '- cosineSimilarity(a, b)',
        '- hybridScore(cf, hot, niche)',
    ], '#6C3483')

    # ═══════════════════════════════════════════════════════════════
    #  Controller classes — one row, 4 boxes + TMDBClient
    # ═══════════════════════════════════════════════════════════════
    CTRL_Y = 4.8
    CTRL_W = 8.4

    draw_class(svc_col_x[0], CTRL_Y, CTRL_W, 'UserController', [
        '- userService: UserService',
    ], [
        '+ Login(ctx)',
        '+ GetProfile(ctx)',
        '+ UpdateProfile(ctx)',
        '+ SetPreferences(ctx)',
        '+ GetPreferences(ctx)',
    ], '#1B4F72')

    draw_class(svc_col_x[1], CTRL_Y, CTRL_W, 'MovieController', [
        '- movieService: MovieService',
    ], [
        '+ GetMovieList(ctx)',
        '+ GetMovieDetail(ctx)',
        '+ GetGenres(ctx)',
        '+ GetHotMovies(ctx)',
        '+ AdminCreateMovie(ctx)',
        '+ AdminImportTMDB(ctx)',
        '+ AdminSyncPopular(ctx)',
    ], '#0E6655')

    draw_class(svc_col_x[2], CTRL_Y, CTRL_W, 'InteractionController', [
        '- interactionSvc: InteractionSvc',
    ], [
        '+ RateMovie(ctx)',
        '+ ToggleFavorite(ctx)',
        '+ CreateComment(ctx)',
        '+ GetMovieComments(ctx)',
        '+ DeleteComment(ctx)',
        '+ AdminGetComments(ctx)',
    ], '#784212')

    draw_class(svc_col_x[3], CTRL_Y, CTRL_W, 'RecController', [
        '- recService: RecService',
    ], [
        '+ GetRecommendations(ctx)',
        '+ RefreshRecommendations()',
    ], '#4A235A')

    # ─── TMDBClient ───
    draw_class(14.0, CTRL_Y - 5.8, 8.0, 'TMDBClient', [
        '- apiKey: string',
        '- baseURL: string',
        '- httpClient: http.Client',
    ], [
        '+ GetGenreList() []Genre',
        '+ SearchMovies(q, page)',
        '+ GetMovieDetail(id)',
        '+ GetPopularMovies(page)',
        '+ GetImageURL(path)',
    ], '#7D3C98')

    # ═══════════════════════════════════════════════════════════════
    #  Relationship arrows
    # ═══════════════════════════════════════════════════════════════
    # Controller → Service (dependency)
    for i in range(4):
        cx = svc_col_x[i] + CTRL_W / 2
        sx = svc_col_x[i] + SVC_W / 2
        arrow_curve(ax, cx, CTRL_Y - 1.5, sx, SVC_Y - 5.0,
                    color='#8899AA', lw=2.0, style='-|>', label='依赖',
                    fontsize=LABEL_FS)

    # Service → Model
    arrow_curve(ax, svc_col_x[0] + SVC_W/2, SVC_Y - 5.5,
                col_x[0] + COL_W/2, ROW2_Y - 1.5,
                color='#2980B9', lw=2.0, style='-|>')
    arrow_curve(ax, svc_col_x[1] + SVC_W/2, SVC_Y - 5.5,
                col_x[1] + COL_W/2, ROW2_Y - 1.5,
                color='#27AE60', lw=2.0, style='-|>')
    arrow_curve(ax, svc_col_x[2] + SVC_W/2, SVC_Y - 5.5,
                col_x[2] + COL_W/2, ROW2_Y - 1.5,
                color='#E67E22', lw=2.0, style='-|>')
    arrow_curve(ax, svc_col_x[3] + SVC_W/2, SVC_Y - 5.5,
                col_x[3] + COL_W/2, ROW2_Y - 1.5,
                color='#6C3483', lw=2.0, style='-|>')

    # Model → Model relationships
    # User → Rating (1:N)
    arrow_curve(ax, col_x[0] + COL_W, ROW1_Y - 2.5,
                col_x[2], ROW1_Y - 2.5,
                color='#5D6D7E', lw=2.0, style='-', label='1:N 评分',
                fontsize=LABEL_FS)
    # User → Favorite (1:N)
    arrow_curve(ax, col_x[0] + COL_W * 0.5, ROW2_Y,
                col_x[0] + COL_W * 0.5, ROW1_Y - 9.0,
                color='#5D6D7E', lw=2.0, style='-', label='1:N 收藏',
                fontsize=LABEL_FS)
    # User → Comment (1:N)
    arrow_curve(ax, col_x[0] + COL_W, ROW1_Y - 4.0,
                col_x[3], ROW1_Y - 4.0,
                color='#5D6D7E', lw=2.0, style='-', label='1:N 评论',
                fontsize=LABEL_FS)
    # Movie → Rating (1:N)
    arrow_curve(ax, col_x[1] + COL_W, ROW1_Y - 3.5,
                col_x[2], ROW1_Y - 5.0,
                color='#5D6D7E', lw=2.0, style='-', label='1:N',
                fontsize=LABEL_FS)
    # Movie ↔ Genre (N:M)
    arrow_curve(ax, col_x[1] + COL_W * 0.5, ROW2_Y,
                col_x[1] + COL_W * 0.5, ROW1_Y - 9.0,
                color='#16A085', lw=2.0, style='-', label='N:M 类型',
                fontsize=LABEL_FS)

    # ─── Layer labels (right side) ───
    ax.text(35.5, ROW1_Y - 4, 'Model\n层', fontsize=16, ha='center',
            va='center', color='#5D6D7E', fontweight='bold',
            bbox=dict(boxstyle='round,pad=0.4', fc='#EBF5FB', ec='#AED6F1', lw=1.5))
    ax.text(35.5, SVC_Y - 3, 'Service\n层', fontsize=16, ha='center',
            va='center', color='#5D6D7E', fontweight='bold',
            bbox=dict(boxstyle='round,pad=0.4', fc='#EBF5FB', ec='#AED6F1', lw=1.5))
    ax.text(35.5, CTRL_Y - 2, 'Controller\n层', fontsize=16, ha='center',
            va='center', color='#5D6D7E', fontweight='bold',
            bbox=dict(boxstyle='round,pad=0.4', fc='#EBF5FB', ec='#AED6F1', lw=1.5))

    # ─── Save ───
    path = os.path.join(OUT, '类图_大字体.png')
    fig.savefig(path, dpi=180, facecolor='#FAFCFE')
    plt.close()
    print(f'Saved: {path}')


if __name__ == '__main__':
    draw_class_diagram_large()
