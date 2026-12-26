-- SQLite version of the VERTEXIA database, rebuilt from the backend's own queries
-- for Wempo's instance. The original project does not publish its full layout.
-- Times are text in UTC, always with six decimals, so text order is time order.

CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT COLLATE NOCASE NOT NULL UNIQUE,
    displayname TEXT COLLATE NOCASE,
    mail TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    password TEXT NOT NULL,
    description TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    unikey TEXT NOT NULL DEFAULT '',
    power INTEGER NOT NULL DEFAULT 0,
    primary_clan INTEGER NOT NULL DEFAULT 0,
    namecolor TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    custom_css TEXT COLLATE NOCASE,
    vermail TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    vermc TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    casom TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    bits INTEGER NOT NULL DEFAULT 0,
    bucks INTEGER NOT NULL DEFAULT 0,
    last_online TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    creation_date TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    last_daily_reward TEXT,
    last_daily_reward_notice TEXT,
    views INTEGER NOT NULL DEFAULT 0,
    feed_captchas INTEGER NOT NULL DEFAULT 0,
    email_verify_token TEXT,
    email_verify_expiry INTEGER,
    pronouns TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    socials TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    music_id INTEGER,
    disable_autoplay INTEGER NOT NULL DEFAULT 0,
    reduced_motion INTEGER NOT NULL DEFAULT 0,
    banner_effect TEXT COLLATE NOCASE NOT NULL DEFAULT 'none',
    banner_text_bg INTEGER NOT NULL DEFAULT 0,
    banner_text_bg_border TEXT COLLATE NOCASE NOT NULL DEFAULT 'A9A9A9',
    banner_text_bg_color TEXT COLLATE NOCASE NOT NULL DEFAULT 'F0F0F0',
    banner_text_bg_opacity INTEGER NOT NULL DEFAULT 78,
    banner_text_bg_text TEXT COLLATE NOCASE NOT NULL DEFAULT '1A202C',
    certified_creator INTEGER NOT NULL DEFAULT 0,
    contributor_badge INTEGER NOT NULL DEFAULT 0,
    hide_inventory INTEGER NOT NULL DEFAULT 0,
    enable_oneko INTEGER NOT NULL DEFAULT 0,
    disable_bgdim INTEGER NOT NULL DEFAULT 0,
    disable_snow INTEGER NOT NULL DEFAULT 0,
    registration_gmail TEXT COLLATE NOCASE GENERATED ALWAYS AS (CASE WHEN lower(trim(mail)) LIKE '%@gmail.com' OR lower(trim(mail)) LIKE '%@googlemail.com' THEN replace(substr(lower(trim(mail)), 1, min(instr(lower(trim(mail)) || '@', '@'), instr(lower(trim(mail)) || '+', '+')) - 1), '.', '') END) STORED
);
CREATE INDEX idx_users_mail ON users (mail);
CREATE INDEX idx_users_registration_gmail ON users (registration_gmail);
CREATE INDEX idx_users_last_online ON users (last_online);

CREATE TABLE account_closures (
    user_id INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    closed_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);

CREATE TABLE remember_tokens (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    thash TEXT NOT NULL UNIQUE,
    exp INTEGER NOT NULL
);
CREATE INDEX idx_remember_tokens_uid ON remember_tokens (uid);

CREATE TABLE registration_ips (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    ip_hash TEXT NOT NULL,
    network_hash TEXT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_registration_ips_network_hash_created_at ON registration_ips (network_hash, created_at);
CREATE INDEX idx_registration_ips_ip_hash_created_at ON registration_ips (ip_hash, created_at);

CREATE TABLE registration_throttles (
    scope TEXT NOT NULL PRIMARY KEY,
    attempts INTEGER NOT NULL DEFAULT 0,
    expires_at INTEGER NOT NULL
);
CREATE INDEX idx_registration_throttles_expires_at ON registration_throttles (expires_at);

CREATE TABLE oldusernames (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    ousername TEXT COLLATE NOCASE NOT NULL UNIQUE,
    creation_date TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_oldusernames_uid ON oldusernames (uid);

CREATE TABLE olddisplaynames (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    odisplayname TEXT COLLATE NOCASE NOT NULL,
    creation_date TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_olddisplaynames_uid ON olddisplaynames (uid);

CREATE TABLE modhist (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    admin_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    action_type TEXT COLLATE NOCASE NOT NULL,
    reason TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    note TEXT COLLATE NOCASE,
    status TEXT COLLATE NOCASE NOT NULL DEFAULT 'active',
    creation_date TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    expires_at TEXT
);
CREATE INDEX idx_modhist_uid_action_type_status ON modhist (uid, action_type, status);

CREATE TABLE avatar (
    id INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    head_color TEXT NOT NULL DEFAULT 'f3b700',
    larm_color TEXT NOT NULL DEFAULT 'f3b700',
    rarm_color TEXT NOT NULL DEFAULT 'f3b700',
    torso_color TEXT NOT NULL DEFAULT 'c60000',
    lleg_color TEXT NOT NULL DEFAULT '650013',
    rleg_color TEXT NOT NULL DEFAULT '650013',
    hat1 INTEGER NOT NULL DEFAULT 0,
    hat2 INTEGER NOT NULL DEFAULT 0,
    hat3 INTEGER NOT NULL DEFAULT 0,
    hat4 INTEGER NOT NULL DEFAULT 0,
    hat5 INTEGER NOT NULL DEFAULT 0,
    tool INTEGER NOT NULL DEFAULT 0,
    shirt INTEGER NOT NULL DEFAULT 0,
    tshirt INTEGER NOT NULL DEFAULT 0,
    pants INTEGER NOT NULL DEFAULT 0,
    face INTEGER NOT NULL DEFAULT 0,
    head TEXT COLLATE NOCASE,
    larm TEXT COLLATE NOCASE,
    rarm TEXT COLLATE NOCASE,
    torso TEXT COLLATE NOCASE,
    lleg TEXT COLLATE NOCASE,
    rleg TEXT COLLATE NOCASE,
    light_color TEXT COLLATE NOCASE,
    light_intensity REAL
);

CREATE TABLE outfits (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT COLLATE NOCASE NOT NULL,
    head_color TEXT NOT NULL DEFAULT 'f3b700',
    larm_color TEXT NOT NULL DEFAULT 'f3b700',
    rarm_color TEXT NOT NULL DEFAULT 'f3b700',
    torso_color TEXT NOT NULL DEFAULT 'c60000',
    lleg_color TEXT NOT NULL DEFAULT '650013',
    rleg_color TEXT NOT NULL DEFAULT '650013',
    hat1 INTEGER NOT NULL DEFAULT 0,
    hat2 INTEGER NOT NULL DEFAULT 0,
    hat3 INTEGER NOT NULL DEFAULT 0,
    hat4 INTEGER NOT NULL DEFAULT 0,
    hat5 INTEGER NOT NULL DEFAULT 0,
    tool INTEGER NOT NULL DEFAULT 0,
    shirt INTEGER NOT NULL DEFAULT 0,
    tshirt INTEGER NOT NULL DEFAULT 0,
    pants INTEGER NOT NULL DEFAULT 0,
    face INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_outfits_user_id ON outfits (user_id);

CREATE TABLE profile_banners (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    banner_type TEXT COLLATE NOCASE NOT NULL DEFAULT 'color',
    color_a TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    color_b TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    angle INTEGER NOT NULL DEFAULT 0,
    status TEXT COLLATE NOCASE NOT NULL DEFAULT 'pending',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    reviewed_at TEXT
);
CREATE INDEX idx_profile_banners_user_id_status ON profile_banners (user_id, status);

CREATE TABLE friends (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    fid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    state TEXT COLLATE NOCASE NOT NULL DEFAULT 'pending',
    UNIQUE (uid, fid)
);
CREATE INDEX idx_friends_fid_state ON friends (fid, state);

CREATE TABLE followers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    follower_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    following_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    UNIQUE (follower_id, following_id)
);
CREATE INDEX idx_followers_following_id ON followers (following_id);

CREATE TABLE community_images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    owner_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    content_type TEXT COLLATE NOCASE NOT NULL,
    content BLOB NOT NULL,
    approved INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_community_images_approved_id ON community_images (approved, id);
CREATE INDEX idx_community_images_owner_id ON community_images (owner_id);

CREATE TABLE feed (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status TEXT COLLATE NOCASE NOT NULL,
    removed TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    edited TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    edit_date TEXT,
    creation_date TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_feed_creation_date_id ON feed (creation_date, id);
CREATE INDEX idx_feed_user_id ON feed (user_id);

CREATE TABLE ffeed (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    userid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status TEXT COLLATE NOCASE NOT NULL,
    removed TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    edited TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    editdate TEXT,
    creationdate TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_ffeed_creationdate_id ON ffeed (creationdate, id);
CREATE INDEX idx_ffeed_userid ON ffeed (userid);

CREATE TABLE feed_images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    feed_id INTEGER NOT NULL,
    feed_type TEXT COLLATE NOCASE NOT NULL CHECK (feed_type IN ('worldwide', 'friends')),
    image_id INTEGER REFERENCES community_images (id) ON DELETE CASCADE
);
CREATE INDEX idx_feed_images_feed_type_feed_id ON feed_images (feed_type, feed_id);
CREATE INDEX idx_feed_images_image_id ON feed_images (image_id);

CREATE TABLE freact (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    fid INTEGER NOT NULL REFERENCES feed (id) ON DELETE CASCADE,
    UNIQUE (uid, fid)
);
CREATE INDEX idx_freact_fid ON freact (fid);

CREATE TABLE ffreact (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    fid INTEGER NOT NULL REFERENCES ffeed (id) ON DELETE CASCADE,
    UNIQUE (uid, fid)
);
CREATE INDEX idx_ffreact_fid ON ffreact (fid);

CREATE TABLE feed_comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    feed_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    parent_id INTEGER,
    feed_type TEXT COLLATE NOCASE NOT NULL CHECK (feed_type IN ('worldwide', 'friends')),
    comment TEXT COLLATE NOCASE NOT NULL,
    removed TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    edited TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    creation_date TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_feed_comments_feed_type_feed_id_creation_date ON feed_comments (feed_type, feed_id, creation_date);
CREATE INDEX idx_feed_comments_user_id ON feed_comments (user_id);
CREATE INDEX idx_feed_comments_parent_id ON feed_comments (parent_id);

CREATE TABLE creact (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    cid INTEGER NOT NULL REFERENCES feed_comments (id) ON DELETE CASCADE,
    UNIQUE (uid, cid)
);
CREATE INDEX idx_creact_cid ON creact (cid);

CREATE TABLE legacy_feed_reply_links (
    legacy_id INTEGER PRIMARY KEY,
    comment_id INTEGER NOT NULL REFERENCES feed_comments (id) ON DELETE CASCADE
);

CREATE TABLE comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    target_type TEXT COLLATE NOCASE NOT NULL CHECK (target_type IN ('shop', 'game')),
    target_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    parent_id INTEGER REFERENCES comments (id) ON DELETE CASCADE,
    body TEXT COLLATE NOCASE NOT NULL,
    original_body TEXT COLLATE NOCASE,
    removed INTEGER NOT NULL DEFAULT 0,
    edited INTEGER NOT NULL DEFAULT 0,
    creation_date TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_comments_target_type_target_id_parent_id_id ON comments (target_type, target_id, parent_id, id);
CREATE INDEX idx_comments_user_id ON comments (user_id);
CREATE INDEX idx_comments_parent_id ON comments (parent_id);

CREATE TABLE forum_boards (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT COLLATE NOCASE NOT NULL,
    description TEXT COLLATE NOCASE
);

CREATE TABLE forum_threads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    board_id INTEGER NOT NULL REFERENCES forum_boards (id),
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title TEXT COLLATE NOCASE NOT NULL,
    body TEXT COLLATE NOCASE NOT NULL,
    pinned INTEGER NOT NULL DEFAULT 0,
    locked INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_forum_threads_board_id_pinned_created_at ON forum_threads (board_id, pinned, created_at);
CREATE INDEX idx_forum_threads_user_id ON forum_threads (user_id);

CREATE TABLE forum_replies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    thread_id INTEGER NOT NULL REFERENCES forum_threads (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body TEXT COLLATE NOCASE NOT NULL,
    quote TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    quote_id INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_forum_replies_thread_id_created_at_id ON forum_replies (thread_id, created_at, id);
CREATE INDEX idx_forum_replies_user_id ON forum_replies (user_id);
CREATE INDEX idx_forum_replies_quote_id ON forum_replies (quote_id);

CREATE TABLE forum_images (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    thread_id INTEGER NOT NULL REFERENCES forum_threads (id) ON DELETE CASCADE,
    reply_id INTEGER REFERENCES forum_replies (id) ON DELETE CASCADE,
    image_id INTEGER REFERENCES community_images (id) ON DELETE CASCADE
);
CREATE INDEX idx_forum_images_thread_id_reply_id ON forum_images (thread_id, reply_id);
CREATE INDEX idx_forum_images_reply_id ON forum_images (reply_id);
CREATE INDEX idx_forum_images_image_id ON forum_images (image_id);

CREATE TABLE clans (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT COLLATE NOCASE NOT NULL UNIQUE,
    slug TEXT COLLATE NOCASE NOT NULL UNIQUE,
    description TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    category TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    approval_only INTEGER NOT NULL DEFAULT 0,
    icon TEXT NOT NULL DEFAULT '',
    banner TEXT NOT NULL DEFAULT '',
    icon_pending TEXT NOT NULL DEFAULT '',
    banner_pending TEXT NOT NULL DEFAULT '',
    color TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    tag TEXT COLLATE NOCASE UNIQUE,
    tag_color TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    owner_id INTEGER NOT NULL REFERENCES users (id),
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_clans_owner_id ON clans (owner_id);
CREATE TRIGGER clans_touch AFTER UPDATE OF name, description, icon, banner, icon_pending, banner_pending ON clans BEGIN
    UPDATE clans SET updated_at = strftime('%Y-%m-%d %H:%M:%S.000000', 'now') WHERE id = NEW.id;
END;

CREATE TABLE clan_roles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    clan_id INTEGER NOT NULL REFERENCES clans (id) ON DELETE CASCADE,
    name TEXT COLLATE NOCASE NOT NULL,
    color TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    permissions INTEGER NOT NULL DEFAULT 0,
    role_rank INTEGER NOT NULL DEFAULT 0,
    is_owner INTEGER NOT NULL DEFAULT 0,
    is_default INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_clan_roles_clan_id_role_rank ON clan_roles (clan_id, role_rank);

CREATE TABLE clan_members (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    clan_id INTEGER NOT NULL REFERENCES clans (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id INTEGER REFERENCES clan_roles (id) ON DELETE SET NULL,
    joined_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    UNIQUE (clan_id, user_id)
);
CREATE INDEX idx_clan_members_user_id ON clan_members (user_id);
CREATE INDEX idx_clan_members_role_id ON clan_members (role_id);

CREATE TABLE clan_join_requests (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    clan_id INTEGER NOT NULL REFERENCES clans (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    message TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    UNIQUE (clan_id, user_id)
);
CREATE INDEX idx_clan_join_requests_user_id ON clan_join_requests (user_id);

CREATE TABLE clan_announcements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    clan_id INTEGER NOT NULL REFERENCES clans (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title TEXT COLLATE NOCASE NOT NULL,
    body TEXT COLLATE NOCASE NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_clan_announcements_clan_id_id ON clan_announcements (clan_id, id);
CREATE INDEX idx_clan_announcements_user_id ON clan_announcements (user_id);

CREATE TABLE clan_wall_posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    clan_id INTEGER NOT NULL REFERENCES clans (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    body TEXT COLLATE NOCASE NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_clan_wall_posts_clan_id_id ON clan_wall_posts (clan_id, id);
CREATE INDEX idx_clan_wall_posts_user_id ON clan_wall_posts (user_id);

CREATE TABLE clan_wall_reactions (
    post_id INTEGER NOT NULL REFERENCES clan_wall_posts (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    PRIMARY KEY (post_id, user_id)
);
CREATE INDEX idx_clan_wall_reactions_user_id ON clan_wall_reactions (user_id);

CREATE TABLE games (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT COLLATE NOCASE NOT NULL,
    description TEXT COLLATE NOCASE,
    creatorid INTEGER REFERENCES users (id),
    genre TEXT COLLATE NOCASE,
    visits INTEGER NOT NULL DEFAULT 0,
    playing INTEGER NOT NULL DEFAULT 0,
    max_players INTEGER NOT NULL DEFAULT 100,
    trigger_warnings TEXT COLLATE NOCASE,
    server TEXT COLLATE NOCASE,
    private INTEGER NOT NULL DEFAULT 0,
    locked INTEGER NOT NULL DEFAULT 0,
    tags TEXT COLLATE NOCASE,
    createdat TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    editedat TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_games_creatorid ON games (creatorid);
CREATE INDEX idx_games_private_locked_playing ON games (private, locked, playing);

CREATE TABLE game_ratings (
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    game_id INTEGER NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    rating TEXT COLLATE NOCASE NOT NULL CHECK (rating IN ('1', '-1')),
    PRIMARY KEY (user_id, game_id)
);
CREATE INDEX idx_game_ratings_game_id_rating ON game_ratings (game_id, rating);

CREATE TABLE shop (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    creator_id INTEGER REFERENCES users (id),
    name TEXT COLLATE NOCASE NOT NULL,
    description TEXT COLLATE NOCASE,
    type TEXT COLLATE NOCASE NOT NULL DEFAULT 'hat',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_shop_creator_id ON shop (creator_id);

CREATE TABLE inventory (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    item_id INTEGER NOT NULL REFERENCES shop (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    UNIQUE (user_id, item_id)
);
CREATE INDEX idx_inventory_item_id ON inventory (item_id);

CREATE TABLE shopitem (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    cid INTEGER NOT NULL DEFAULT 0,
    creator_type TEXT COLLATE NOCASE NOT NULL DEFAULT 'user',
    name TEXT COLLATE NOCASE NOT NULL,
    description TEXT COLLATE NOCASE,
    type TEXT COLLATE NOCASE NOT NULL DEFAULT 'hat',
    bucks INTEGER NOT NULL DEFAULT 0,
    bits INTEGER NOT NULL DEFAULT 0,
    special TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    stock INTEGER NOT NULL DEFAULT 0,
    deleted INTEGER NOT NULL DEFAULT 0,
    ugc TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    approval_state TEXT COLLATE NOCASE NOT NULL DEFAULT 'pending',
    onsale TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    originaltitle TEXT COLLATE NOCASE,
    originaldescription TEXT COLLATE NOCASE,
    createdat TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    updatedat TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    original_stock INTEGER NOT NULL DEFAULT 0,
    rap INTEGER NOT NULL DEFAULT 0,
    offsale TEXT COLLATE NOCASE NOT NULL DEFAULT 'false',
    transform TEXT COLLATE NOCASE,
    post_to_discord INTEGER NOT NULL DEFAULT 0,
    media_revision TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_shopitem_approval_state_deleted_createdat ON shopitem (approval_state, deleted, createdat);
CREATE INDEX idx_shopitem_creator_type_cid ON shopitem (creator_type, cid);

CREATE TABLE crate (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    iid INTEGER NOT NULL REFERENCES shopitem (id),
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    bv TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    aid INTEGER NOT NULL DEFAULT 0,
    price INTEGER NOT NULL DEFAULT 0,
    date TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_crate_uid_iid ON crate (uid, iid);
CREATE INDEX idx_crate_iid ON crate (iid);

CREATE TABLE shop_special_copies (
    crate_id INTEGER PRIMARY KEY REFERENCES crate (id) ON DELETE CASCADE,
    item_id INTEGER NOT NULL REFERENCES shopitem (id),
    serial INTEGER NOT NULL,
    listing_price INTEGER NOT NULL DEFAULT 0,
    listing_version INTEGER NOT NULL DEFAULT 0,
    UNIQUE (item_id, serial)
);
CREATE INDEX idx_shop_special_copies_item_id_listing_price_serial ON shop_special_copies (item_id, listing_price, serial);

CREATE TABLE shop_gifts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    item_id INTEGER NOT NULL,
    serial INTEGER NOT NULL DEFAULT 0,
    sender_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    recipient_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_shop_gifts_recipient_id_id ON shop_gifts (recipient_id, id);
CREATE INDEX idx_shop_gifts_sender_id ON shop_gifts (sender_id);
CREATE INDEX idx_shop_gifts_created_at_id ON shop_gifts (created_at, id);

CREATE TABLE trade_preferences (
    user_id INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    enabled INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE trade_offers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sender_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    receiver_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    sender_vertices INTEGER NOT NULL DEFAULT 0,
    receiver_vertices INTEGER NOT NULL DEFAULT 0,
    state TEXT COLLATE NOCASE NOT NULL DEFAULT 'pending',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    expires_at TEXT NOT NULL,
    closed_at TEXT,
    counter_of INTEGER,
    legacy_id INTEGER UNIQUE,
    request_key TEXT,
    UNIQUE (sender_id, request_key)
);
CREATE INDEX idx_trade_offers_receiver_id_state_expires_at ON trade_offers (receiver_id, state, expires_at);
CREATE INDEX idx_trade_offers_sender_id_state ON trade_offers (sender_id, state);
CREATE INDEX idx_trade_offers_state_closed_at_id ON trade_offers (state, closed_at, id);

CREATE TABLE trade_offer_items (
    trade_id INTEGER NOT NULL REFERENCES trade_offers (id) ON DELETE CASCADE,
    side TEXT COLLATE NOCASE NOT NULL,
    slot INTEGER NOT NULL,
    crate_id INTEGER NOT NULL,
    item_id INTEGER NOT NULL,
    item_name TEXT COLLATE NOCASE NOT NULL,
    item_type TEXT COLLATE NOCASE NOT NULL,
    serial INTEGER NOT NULL DEFAULT 0,
    copy_version INTEGER,
    PRIMARY KEY (trade_id, side, slot)
);
CREATE INDEX idx_trade_offer_items_crate_id ON trade_offer_items (crate_id);

CREATE TABLE economy_transactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    kind TEXT COLLATE NOCASE NOT NULL CHECK (kind IN ('purchase', 'resale', 'exchange')),
    actor_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    counterparty_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    item_id INTEGER,
    serial INTEGER NOT NULL DEFAULT 0,
    vertices INTEGER NOT NULL DEFAULT 0,
    tickets INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_economy_transactions_created_at_id ON economy_transactions (created_at, id);
CREATE INDEX idx_economy_transactions_actor_id ON economy_transactions (actor_id);
CREATE INDEX idx_economy_transactions_counterparty_id ON economy_transactions (counterparty_id);

CREATE TABLE economy_reset_run (
    id INTEGER PRIMARY KEY CHECK (id = 1)
);

CREATE TABLE economy_reset_totals (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    vertices INTEGER NOT NULL DEFAULT 0,
    tickets INTEGER NOT NULL DEFAULT 0,
    specials INTEGER NOT NULL DEFAULT 0,
    tickets_per_vertex INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE economy_reset_balances (
    user_id INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    vertices INTEGER NOT NULL DEFAULT 0,
    tickets INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE economy_reset_intro_completions (
    user_id INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    completed_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);

CREATE TABLE economy_reset_vault_items (
    item_id INTEGER PRIMARY KEY REFERENCES shopitem (id),
    original_supply INTEGER NOT NULL DEFAULT 0,
    released_at TEXT
);

CREATE TABLE economy_reset_vault_copies (
    crate_id INTEGER PRIMARY KEY,
    item_id INTEGER NOT NULL,
    serial INTEGER,
    owner_id INTEGER REFERENCES users (id) ON DELETE SET NULL
);
CREATE INDEX idx_economy_reset_vault_copies_item_id_serial ON economy_reset_vault_copies (item_id, serial);
CREATE INDEX idx_economy_reset_vault_copies_owner_id ON economy_reset_vault_copies (owner_id);

CREATE TABLE promo_codes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    code TEXT COLLATE NOCASE NOT NULL UNIQUE,
    item_id INTEGER REFERENCES shopitem (id),
    vertices INTEGER NOT NULL DEFAULT 0,
    tickets INTEGER NOT NULL DEFAULT 0,
    created_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    max_uses INTEGER CHECK (max_uses > 0),
    end_date TEXT COLLATE NOCASE,
    claims INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE promo_code_redemptions (
    promo_code_id INTEGER NOT NULL REFERENCES promo_codes (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    redeemed_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    PRIMARY KEY (promo_code_id, user_id)
);
CREATE INDEX idx_promo_code_redemptions_user_id ON promo_code_redemptions (user_id);
CREATE INDEX idx_promo_code_redemptions_redeemed_at ON promo_code_redemptions (redeemed_at);

CREATE TABLE message_threads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_low INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user_high INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    read_low INTEGER NOT NULL DEFAULT 0,
    read_high INTEGER NOT NULL DEFAULT 0,
    UNIQUE (user_low, user_high)
);
CREATE INDEX idx_message_threads_user_high ON message_threads (user_high);

CREATE TABLE direct_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    thread_id INTEGER NOT NULL REFERENCES message_threads (id) ON DELETE CASCADE,
    sender_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    client_key BLOB NOT NULL,
    body TEXT COLLATE NOCASE NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    UNIQUE (thread_id, sender_id, client_key)
);
CREATE INDEX idx_direct_messages_thread_id_id ON direct_messages (thread_id, id);
CREATE INDEX idx_direct_messages_sender_id ON direct_messages (sender_id);

CREATE TABLE message_groups (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT COLLATE NOCASE NOT NULL,
    created_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    client_key BLOB,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    UNIQUE (created_by, client_key)
);

CREATE TABLE message_group_members (
    group_id INTEGER NOT NULL REFERENCES message_groups (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    slot INTEGER NOT NULL DEFAULT 0,
    read_id INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (group_id, user_id)
);
CREATE INDEX idx_message_group_members_user_id ON message_group_members (user_id);

CREATE TABLE group_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    thread_id INTEGER NOT NULL REFERENCES message_groups (id) ON DELETE CASCADE,
    sender_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    client_key BLOB NOT NULL,
    body TEXT COLLATE NOCASE NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    UNIQUE (thread_id, sender_id, client_key)
);
CREATE INDEX idx_group_messages_thread_id_id ON group_messages (thread_id, id);
CREATE INDEX idx_group_messages_sender_id ON group_messages (sender_id);

CREATE TABLE message_send_limits (
    user_id INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    last_sent_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);

CREATE TABLE archived_message_threads (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);

CREATE TABLE archived_message_members (
    thread_id INTEGER NOT NULL REFERENCES archived_message_threads (id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    PRIMARY KEY (thread_id, user_id)
);
CREATE INDEX idx_archived_message_members_user_id ON archived_message_members (user_id);

CREATE TABLE archived_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    thread_id INTEGER NOT NULL REFERENCES archived_message_threads (id) ON DELETE CASCADE,
    sender_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    is_system INTEGER NOT NULL DEFAULT 0,
    body TEXT COLLATE NOCASE NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);
CREATE INDEX idx_archived_messages_thread_id_id ON archived_messages (thread_id, id);
CREATE INDEX idx_archived_messages_sender_id ON archived_messages (sender_id);

CREATE TABLE reports (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    reporter_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    target_type TEXT COLLATE NOCASE NOT NULL,
    target_id INTEGER,
    legacy_id INTEGER,
    legacy_target_id INTEGER,
    reason TEXT COLLATE NOCASE NOT NULL,
    details TEXT COLLATE NOCASE NOT NULL DEFAULT '',
    status TEXT COLLATE NOCASE NOT NULL DEFAULT 'pending',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    reviewer_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    reviewed_at TEXT
);
CREATE INDEX idx_reports_status_id ON reports (status, id);
CREATE INDEX idx_reports_reporter_id ON reports (reporter_id);
CREATE INDEX idx_reports_reviewer_id ON reports (reviewer_id);

CREATE TABLE assets (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    uid INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name TEXT COLLATE NOCASE NOT NULL,
    description TEXT COLLATE NOCASE,
    type TEXT COLLATE NOCASE NOT NULL,
    file_path TEXT NOT NULL,
    approval_state TEXT COLLATE NOCASE NOT NULL DEFAULT 'pending',
    reviewer_id INTEGER REFERENCES users (id) ON DELETE SET NULL,
    review_note TEXT COLLATE NOCASE,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now')),
    reviewed_at TEXT
);
CREATE INDEX idx_assets_uid ON assets (uid);
CREATE INDEX idx_assets_approval_state_id ON assets (approval_state, id);
CREATE INDEX idx_assets_reviewer_id ON assets (reviewer_id);

CREATE TABLE submission_filter_settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    enabled INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE jev_cache (
    content_hash TEXT NOT NULL PRIMARY KEY,
    result TEXT COLLATE NOCASE NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%S.000000', 'now'))
);

CREATE TABLE discord_notification_preferences (
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    discord_id TEXT NOT NULL,
    mode TEXT COLLATE NOCASE NOT NULL DEFAULT 'always',
    timezone TEXT COLLATE NOCASE NOT NULL DEFAULT 'UTC',
    start_minute INTEGER NOT NULL DEFAULT 480,
    end_minute INTEGER NOT NULL DEFAULT 1320,
    outside_hours TEXT COLLATE NOCASE NOT NULL DEFAULT 'skip',
    include_preview INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, kind)
);
CREATE INDEX idx_discord_notification_preferences_kind_user_id ON discord_notification_preferences (kind, user_id);

CREATE TABLE discord_notification_evidence (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at INTEGER NOT NULL
);
CREATE INDEX idx_discord_notification_evidence_created_at ON discord_notification_evidence (created_at);

CREATE TABLE discord_notification_evidence_chunks (
    evidence_id INTEGER NOT NULL REFERENCES discord_notification_evidence (id) ON DELETE CASCADE,
    file_index INTEGER NOT NULL,
    chunk_index INTEGER NOT NULL,
    filename TEXT NOT NULL,
    content BLOB NOT NULL,
    PRIMARY KEY (evidence_id, file_index, chunk_index)
);

CREATE TABLE discord_notification_outbox (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    kind TEXT NOT NULL,
    discord_id TEXT NOT NULL,
    path TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    next_attempt INTEGER NOT NULL,
    attempts INTEGER NOT NULL DEFAULT 0,
    lease_until INTEGER NOT NULL DEFAULT 0,
    actor_id INTEGER,
    details_json TEXT COLLATE NOCASE,
    preview_text TEXT COLLATE NOCASE,
    evidence_id INTEGER REFERENCES discord_notification_evidence (id),
    FOREIGN KEY (user_id, kind) REFERENCES discord_notification_preferences (user_id, kind) ON DELETE CASCADE
);
CREATE INDEX idx_discord_notification_outbox_next_attempt_id ON discord_notification_outbox (next_attempt, id);
CREATE INDEX idx_discord_notification_outbox_user_id_kind ON discord_notification_outbox (user_id, kind);
CREATE INDEX idx_discord_notification_outbox_evidence_id ON discord_notification_outbox (evidence_id);
