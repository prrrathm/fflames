-- ============================================================================
-- TIKTOK-LIKE PLATFORM DATABASE SCHEMA
-- ============================================================================

-- ============================================================================
-- DROP EXISTING TABLES (HANDLE COLLISIONS)
-- ============================================================================

-- Drop existing GORM-based tables
DROP TABLE IF EXISTS content_groups CASCADE;
DROP TABLE IF EXISTS contents CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- Drop new schema tables in reverse dependency order
DROP TABLE IF EXISTS chunk_delivery_events CASCADE;
DROP TABLE IF EXISTS video_chunks CASCADE;
DROP TABLE IF EXISTS video_variants CASCADE;
DROP TABLE IF EXISTS search_history CASCADE;
DROP TABLE IF EXISTS reports CASCADE;
DROP TABLE IF EXISTS video_features CASCADE;
DROP TABLE IF EXISTS user_features CASCADE;
DROP TABLE IF EXISTS sound_embeddings CASCADE;
DROP TABLE IF EXISTS user_embeddings CASCADE;
DROP TABLE IF EXISTS video_embeddings CASCADE;
DROP TABLE IF EXISTS notifications CASCADE;
DROP TABLE IF EXISTS engagement_events CASCADE;
DROP TABLE IF EXISTS video_views CASCADE;
DROP TABLE IF EXISTS video_shares CASCADE;
DROP TABLE IF EXISTS video_saves CASCADE;
DROP TABLE IF EXISTS collections CASCADE;
DROP TABLE IF EXISTS video_likes CASCADE;
DROP TABLE IF EXISTS comment_mentions CASCADE;
DROP TABLE IF EXISTS comment_likes CASCADE;
DROP TABLE IF EXISTS comments CASCADE;
DROP TABLE IF EXISTS video_mentions CASCADE;
DROP TABLE IF EXISTS video_hashtags CASCADE;
DROP TABLE IF EXISTS hashtags CASCADE;
DROP TABLE IF EXISTS video_stats CASCADE;
DROP TABLE IF EXISTS sounds CASCADE;
DROP TABLE IF EXISTS videos CASCADE;
DROP TABLE IF EXISTS user_blocks CASCADE;
DROP TABLE IF EXISTS user_follows CASCADE;
DROP TABLE IF EXISTS user_stats CASCADE;
DROP TABLE IF EXISTS user_profiles CASCADE;
DROP TABLE IF EXISTS messages CASCADE;
DROP TABLE IF EXISTS conversation_participants CASCADE;
DROP TABLE IF EXISTS conversations CASCADE;

-- Drop views
DROP VIEW IF EXISTS user_profile_view CASCADE;
DROP VIEW IF EXISTS video_feed_view CASCADE;

-- Extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "vector";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";

-- ============================================================================
-- USERS & PROFILES
-- ============================================================================

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    username VARCHAR(30) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(20) UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'deleted')),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_phone ON users(phone) WHERE phone IS NOT NULL;
CREATE INDEX idx_users_status ON users(status);
CREATE INDEX idx_users_created_at ON users(created_at DESC);

CREATE TABLE user_profiles (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    display_name VARCHAR(50),
    bio VARCHAR(500),
    avatar_url TEXT,
    cover_url TEXT,
    website VARCHAR(255),
    location VARCHAR(100),
    date_of_birth DATE,
    is_verified BOOLEAN DEFAULT FALSE,
    is_private BOOLEAN DEFAULT FALSE,
    allow_comments VARCHAR(20) DEFAULT 'everyone' CHECK (allow_comments IN ('everyone', 'followers', 'none')),
    allow_duets VARCHAR(20) DEFAULT 'everyone' CHECK (allow_duets IN ('everyone', 'followers', 'none')),
    allow_stitches VARCHAR(20) DEFAULT 'everyone' CHECK (allow_stitches IN ('everyone', 'followers', 'none')),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_user_profiles_is_verified ON user_profiles(is_verified) WHERE is_verified = TRUE;
CREATE INDEX idx_user_profiles_display_name ON user_profiles USING gin(display_name gin_trgm_ops);

CREATE TABLE user_stats (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    follower_count BIGINT DEFAULT 0,
    following_count BIGINT DEFAULT 0,
    video_count BIGINT DEFAULT 0,
    total_likes BIGINT DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_user_stats_follower_count ON user_stats(follower_count DESC);

CREATE TABLE user_follows (
    follower_id UUID REFERENCES users(id) ON DELETE CASCADE,
    following_id UUID REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (follower_id, following_id)
);

CREATE INDEX idx_user_follows_following ON user_follows(following_id, created_at DESC);
CREATE INDEX idx_user_follows_follower ON user_follows(follower_id, created_at DESC);

CREATE TABLE user_blocks (
    blocker_id UUID REFERENCES users(id) ON DELETE CASCADE,
    blocked_id UUID REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (blocker_id, blocked_id)
);

CREATE INDEX idx_user_blocks_blocked ON user_blocks(blocked_id);

-- ============================================================================
-- SOUNDS
-- ============================================================================

CREATE TABLE sounds (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(255) NOT NULL,
    artist VARCHAR(255),
    audio_url TEXT NOT NULL,
    duration_ms INTEGER NOT NULL,
    cover_image_url TEXT,
    original_video_id UUID,
    is_original BOOLEAN DEFAULT FALSE,
    usage_count BIGINT DEFAULT 0,
    is_banned BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_sounds_usage_count ON sounds(usage_count DESC);
CREATE INDEX idx_sounds_title ON sounds USING gin(title gin_trgm_ops);
CREATE INDEX idx_sounds_artist ON sounds USING gin(artist gin_trgm_ops);
CREATE INDEX idx_sounds_is_banned ON sounds(is_banned) WHERE is_banned = TRUE;

-- ============================================================================
-- VIDEOS
-- ============================================================================

CREATE TABLE videos (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    caption VARCHAR(2200),

    -- Streaming manifests (stored in bucket)
    dash_manifest_url TEXT,  -- MPD file for DASH
    hls_manifest_url TEXT,   -- M3U8 file for HLS

    -- Original upload info
    original_file_url TEXT,  -- Original uploaded file (for reprocessing)
    thumbnail_url TEXT,
    duration_ms INTEGER NOT NULL,
    width INTEGER,
    height INTEGER,
    original_file_size_bytes BIGINT,

    -- Processing status
    status VARCHAR(20) DEFAULT 'processing' CHECK (status IN ('uploading', 'processing', 'encoding', 'published', 'failed', 'deleted', 'banned')),
    encoding_progress INTEGER DEFAULT 0, -- 0-100%
    encoding_job_id VARCHAR(255), -- Reference to encoding service job

    -- Settings
    visibility VARCHAR(20) DEFAULT 'public' CHECK (visibility IN ('public', 'private', 'followers_only')),
    allow_comments BOOLEAN DEFAULT TRUE,
    allow_duets BOOLEAN DEFAULT TRUE,
    allow_stitches BOOLEAN DEFAULT TRUE,
    is_ad BOOLEAN DEFAULT FALSE,

    -- Relations
    original_video_id UUID REFERENCES videos(id) ON DELETE SET NULL,
    sound_id UUID REFERENCES sounds(id) ON DELETE SET NULL,
    sound_start_time_ms INTEGER DEFAULT 0,

    published_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_videos_user_id ON videos(user_id, status, created_at DESC);
CREATE INDEX idx_videos_status_published ON videos(status, published_at DESC);
CREATE INDEX idx_videos_original_video ON videos(original_video_id) WHERE original_video_id IS NOT NULL;
CREATE INDEX idx_videos_sound_id ON videos(sound_id) WHERE sound_id IS NOT NULL;
CREATE INDEX idx_videos_caption ON videos USING gin(caption gin_trgm_ops);
CREATE INDEX idx_videos_is_ad ON videos(is_ad) WHERE is_ad = TRUE;

ALTER TABLE sounds ADD CONSTRAINT fk_sounds_original_video 
    FOREIGN KEY (original_video_id) REFERENCES videos(id) ON DELETE SET NULL;

CREATE TABLE video_stats (
    video_id UUID PRIMARY KEY REFERENCES videos(id) ON DELETE CASCADE,
    view_count BIGINT DEFAULT 0,
    like_count BIGINT DEFAULT 0,
    comment_count BIGINT DEFAULT 0,
    share_count BIGINT DEFAULT 0,
    save_count BIGINT DEFAULT 0,
    duet_count BIGINT DEFAULT 0,
    avg_watch_percent FLOAT DEFAULT 0,
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_video_stats_view_count ON video_stats(view_count DESC);
CREATE INDEX idx_video_stats_like_count ON video_stats(like_count DESC);

-- ============================================================================
-- VIDEO STREAMING (DASH/HLS)
-- ============================================================================

-- Different quality variants for adaptive bitrate streaming
CREATE TABLE video_variants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    video_id UUID REFERENCES videos(id) ON DELETE CASCADE NOT NULL,

    -- Quality specifications
    quality_label VARCHAR(20) NOT NULL, -- '360p', '480p', '720p', '1080p', '1440p', '4k'
    width INTEGER NOT NULL,
    height INTEGER NOT NULL,
    bitrate_kbps INTEGER NOT NULL,
    framerate INTEGER, -- 24, 30, 60, etc.

    -- Codec info
    video_codec VARCHAR(20) NOT NULL, -- 'h264', 'h265', 'vp9', 'av1'
    audio_codec VARCHAR(20), -- 'aac', 'opus', 'mp3'

    -- Storage
    playlist_url TEXT NOT NULL, -- M3U8 or segment list URL in bucket
    total_size_bytes BIGINT DEFAULT 0,
    segment_duration_ms INTEGER DEFAULT 4000, -- Typical: 2-10 seconds
    total_segments INTEGER DEFAULT 0,

    -- Status
    status VARCHAR(20) DEFAULT 'encoding' CHECK (status IN ('encoding', 'ready', 'failed')),
    encoding_completed_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(video_id, quality_label)
);

CREATE INDEX idx_video_variants_video ON video_variants(video_id, quality_label);
CREATE INDEX idx_video_variants_status ON video_variants(status) WHERE status != 'ready';

-- Individual video segments/chunks for streaming
CREATE TABLE video_chunks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    variant_id UUID REFERENCES video_variants(id) ON DELETE CASCADE NOT NULL,
    video_id UUID REFERENCES videos(id) ON DELETE CASCADE NOT NULL, -- Denormalized for faster queries

    -- Chunk identification
    sequence_number INTEGER NOT NULL, -- 0, 1, 2, 3... for playback order
    start_time_ms INTEGER NOT NULL,
    end_time_ms INTEGER NOT NULL,
    duration_ms INTEGER GENERATED ALWAYS AS (end_time_ms - start_time_ms) STORED,

    -- Storage
    bucket_key TEXT NOT NULL, -- S3/GCS/Minio key: videos/{video_id}/{quality}/{sequence}.m4s
    bucket_name VARCHAR(100) NOT NULL,
    cdn_url TEXT, -- CDN URL for direct access

    -- Metadata
    size_bytes BIGINT NOT NULL,
    checksum VARCHAR(64), -- MD5 or SHA256 for integrity
    is_keyframe BOOLEAN DEFAULT FALSE, -- True if starts with I-frame (seekable)

    -- Status
    status VARCHAR(20) DEFAULT 'processing' CHECK (status IN ('processing', 'ready', 'failed')),
    uploaded_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(variant_id, sequence_number)
);

CREATE INDEX idx_video_chunks_variant_seq ON video_chunks(variant_id, sequence_number);
CREATE INDEX idx_video_chunks_video ON video_chunks(video_id, sequence_number);
CREATE INDEX idx_video_chunks_bucket ON video_chunks(bucket_name, bucket_key);
CREATE INDEX idx_video_chunks_status ON video_chunks(status) WHERE status != 'ready';
CREATE INDEX idx_video_chunks_keyframe ON video_chunks(variant_id, is_keyframe) WHERE is_keyframe = TRUE;

-- Kafka chunk delivery tracking (for analytics and debugging)
CREATE TABLE chunk_delivery_events (
    id BIGSERIAL PRIMARY KEY,
    chunk_id UUID REFERENCES video_chunks(id) ON DELETE SET NULL,
    video_id UUID NOT NULL, -- Denormalized
    variant_id UUID NOT NULL, -- Denormalized

    -- Request info
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    session_id VARCHAR(64),
    sequence_number INTEGER NOT NULL,

    -- Delivery info
    kafka_topic VARCHAR(100),
    kafka_partition INTEGER,
    kafka_offset BIGINT,
    delivery_status VARCHAR(20) CHECK (delivery_status IN ('queued', 'sent', 'acknowledged', 'failed')),

    -- Network info
    bytes_sent BIGINT,
    client_ip INET,
    cdn_cache_status VARCHAR(20), -- 'HIT', 'MISS', 'BYPASS'

    -- Timing
    request_time_ms INTEGER, -- Time to process request
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Partitioned by time for efficient querying (consider pg_partman for production)
CREATE INDEX idx_chunk_delivery_created ON chunk_delivery_events(created_at DESC);
CREATE INDEX idx_chunk_delivery_chunk ON chunk_delivery_events(chunk_id, created_at DESC);
CREATE INDEX idx_chunk_delivery_video ON chunk_delivery_events(video_id, created_at DESC);
CREATE INDEX idx_chunk_delivery_user ON chunk_delivery_events(user_id, created_at DESC) WHERE user_id IS NOT NULL;
CREATE INDEX idx_chunk_delivery_session ON chunk_delivery_events(session_id, sequence_number) WHERE session_id IS NOT NULL;
CREATE INDEX idx_chunk_delivery_kafka ON chunk_delivery_events(kafka_topic, kafka_partition, kafka_offset);

-- ============================================================================
-- HASHTAGS
-- ============================================================================

CREATE TABLE hashtags (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) UNIQUE NOT NULL,
    display_name VARCHAR(100) NOT NULL,
    video_count BIGINT DEFAULT 0,
    view_count BIGINT DEFAULT 0,
    is_banned BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_hashtags_name ON hashtags(name);
CREATE INDEX idx_hashtags_video_count ON hashtags(video_count DESC);
CREATE INDEX idx_hashtags_is_banned ON hashtags(is_banned) WHERE is_banned = TRUE;

CREATE TABLE video_hashtags (
    video_id UUID REFERENCES videos(id) ON DELETE CASCADE,
    hashtag_id UUID REFERENCES hashtags(id) ON DELETE CASCADE,
    position INTEGER,
    PRIMARY KEY (video_id, hashtag_id)
);

CREATE INDEX idx_video_hashtags_hashtag ON video_hashtags(hashtag_id, video_id);

-- ============================================================================
-- MENTIONS
-- ============================================================================

CREATE TABLE video_mentions (
    video_id UUID REFERENCES videos(id) ON DELETE CASCADE,
    mentioned_user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    position INTEGER,
    PRIMARY KEY (video_id, mentioned_user_id)
);

CREATE INDEX idx_video_mentions_user ON video_mentions(mentioned_user_id, video_id);

-- ============================================================================
-- COMMENTS
-- ============================================================================

CREATE TABLE comments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    video_id UUID REFERENCES videos(id) ON DELETE CASCADE NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    parent_id UUID REFERENCES comments(id) ON DELETE CASCADE,
    reply_to_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    content VARCHAR(1000) NOT NULL,
    like_count BIGINT DEFAULT 0,
    reply_count BIGINT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'visible' CHECK (status IN ('visible', 'hidden', 'deleted')),
    is_pinned BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_comments_video_toplevel ON comments(video_id, created_at DESC) WHERE parent_id IS NULL;
CREATE INDEX idx_comments_video_top ON comments(video_id, like_count DESC) WHERE parent_id IS NULL;
CREATE INDEX idx_comments_parent ON comments(parent_id, created_at ASC) WHERE parent_id IS NOT NULL;
CREATE INDEX idx_comments_user ON comments(user_id, created_at DESC);
CREATE INDEX idx_comments_pinned ON comments(video_id, is_pinned) WHERE is_pinned = TRUE;

CREATE TABLE comment_likes (
    comment_id UUID REFERENCES comments(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (comment_id, user_id)
);

CREATE INDEX idx_comment_likes_user ON comment_likes(user_id, comment_id);

CREATE TABLE comment_mentions (
    comment_id UUID REFERENCES comments(id) ON DELETE CASCADE,
    mentioned_user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (comment_id, mentioned_user_id)
);

CREATE INDEX idx_comment_mentions_user ON comment_mentions(mentioned_user_id);

-- ============================================================================
-- ENGAGEMENTS
-- ============================================================================

CREATE TABLE video_likes (
    video_id UUID REFERENCES videos(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (video_id, user_id)
);

CREATE INDEX idx_video_likes_user ON video_likes(user_id, created_at DESC);

CREATE TABLE collections (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    name VARCHAR(100) NOT NULL,
    is_private BOOLEAN DEFAULT TRUE,
    video_count BIGINT DEFAULT 0,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_collections_user ON collections(user_id, created_at DESC);

CREATE TABLE video_saves (
    video_id UUID REFERENCES videos(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    collection_id UUID REFERENCES collections(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    PRIMARY KEY (video_id, user_id)
);

CREATE INDEX idx_video_saves_user ON video_saves(user_id, created_at DESC);
CREATE INDEX idx_video_saves_collection ON video_saves(collection_id, created_at DESC) WHERE collection_id IS NOT NULL;

CREATE TABLE video_shares (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    video_id UUID REFERENCES videos(id) ON DELETE CASCADE NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    share_type VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_video_shares_video ON video_shares(video_id, created_at DESC);
CREATE INDEX idx_video_shares_user ON video_shares(user_id, created_at DESC) WHERE user_id IS NOT NULL;

-- ============================================================================
-- ENGAGEMENT EVENTS (FOR ML TRAINING)
-- ============================================================================

CREATE TABLE video_views (
    id BIGSERIAL PRIMARY KEY,
    video_id UUID NOT NULL,
    user_id UUID,
    session_id VARCHAR(64),
    watch_duration_ms INTEGER NOT NULL,
    total_duration_ms INTEGER NOT NULL,
    watch_percent FLOAT GENERATED ALWAYS AS (
        CASE WHEN total_duration_ms > 0 
        THEN (watch_duration_ms::FLOAT / total_duration_ms) 
        ELSE 0 END
    ) STORED,
    looped BOOLEAN DEFAULT FALSE,
    source VARCHAR(30),
    device_type VARCHAR(20),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_video_views_video ON video_views(video_id, created_at DESC);
CREATE INDEX idx_video_views_user ON video_views(user_id, created_at DESC) WHERE user_id IS NOT NULL;
CREATE INDEX idx_video_views_created ON video_views(created_at DESC);

CREATE TABLE engagement_events (
    id BIGSERIAL PRIMARY KEY,
    event_type VARCHAR(30) NOT NULL,
    user_id UUID NOT NULL,
    target_type VARCHAR(20) NOT NULL,
    target_id UUID NOT NULL,
    metadata JSONB,
    session_id VARCHAR(64),
    device_type VARCHAR(20),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_engagement_events_user ON engagement_events(user_id, created_at DESC);
CREATE INDEX idx_engagement_events_target ON engagement_events(target_type, target_id, created_at DESC);
CREATE INDEX idx_engagement_events_type ON engagement_events(event_type, created_at DESC);

-- ============================================================================
-- NOTIFICATIONS
-- ============================================================================

CREATE TABLE notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    type VARCHAR(30) NOT NULL,
    actor_id UUID REFERENCES users(id) ON DELETE CASCADE,
    target_type VARCHAR(20),
    target_id UUID,
    content_preview VARCHAR(200),
    is_read BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_notifications_user_unread ON notifications(user_id, is_read, created_at DESC);
CREATE INDEX idx_notifications_user ON notifications(user_id, created_at DESC);

-- ============================================================================
-- VECTOR EMBEDDINGS
-- ============================================================================

CREATE TABLE video_embeddings (
    video_id UUID PRIMARY KEY REFERENCES videos(id) ON DELETE CASCADE,
    visual_embedding vector(512),
    audio_embedding vector(256),
    text_embedding vector(384),
    combined_embedding vector(384),
    model_version VARCHAR(20),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_video_embeddings_combined ON video_embeddings 
    USING ivfflat (combined_embedding vector_cosine_ops) WITH (lists = 1000);
CREATE INDEX idx_video_embeddings_visual ON video_embeddings 
    USING ivfflat (visual_embedding vector_cosine_ops) WITH (lists = 1000);

CREATE TABLE user_embeddings (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    preference_embedding vector(384),
    content_style_embedding vector(384),
    model_version VARCHAR(20),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_user_embeddings_preference ON user_embeddings 
    USING ivfflat (preference_embedding vector_cosine_ops) WITH (lists = 500);

CREATE TABLE sound_embeddings (
    sound_id UUID PRIMARY KEY REFERENCES sounds(id) ON DELETE CASCADE,
    audio_embedding vector(256),
    model_version VARCHAR(20),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_sound_embeddings_audio ON sound_embeddings 
    USING ivfflat (audio_embedding vector_cosine_ops) WITH (lists = 200);

-- ============================================================================
-- RECOMMENDATION FEATURES
-- ============================================================================

CREATE TABLE user_features (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    avg_watch_percent_7d FLOAT DEFAULT 0,
    avg_watch_percent_30d FLOAT DEFAULT 0,
    like_rate_7d FLOAT DEFAULT 0,
    comment_rate_7d FLOAT DEFAULT 0,
    share_rate_7d FLOAT DEFAULT 0,
    preferred_categories JSONB DEFAULT '{}',
    preferred_durations JSONB DEFAULT '{}',
    active_hours JSONB DEFAULT '{}',
    session_frequency FLOAT DEFAULT 0,
    avg_session_length_ms BIGINT DEFAULT 0,
    computed_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE video_features (
    video_id UUID PRIMARY KEY REFERENCES videos(id) ON DELETE CASCADE,
    engagement_rate FLOAT DEFAULT 0,
    completion_rate FLOAT DEFAULT 0,
    like_rate FLOAT DEFAULT 0,
    comment_rate FLOAT DEFAULT 0,
    share_rate FLOAT DEFAULT 0,
    virality_score FLOAT DEFAULT 0,
    quality_score FLOAT DEFAULT 0,
    trending_score FLOAT DEFAULT 0,
    computed_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_video_features_trending ON video_features(trending_score DESC);
CREATE INDEX idx_video_features_quality ON video_features(quality_score DESC);

-- ============================================================================
-- REPORTS & MODERATION
-- ============================================================================

CREATE TABLE reports (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    reporter_id UUID REFERENCES users(id) ON DELETE SET NULL,
    target_type VARCHAR(20) NOT NULL,
    target_id UUID NOT NULL,
    reason VARCHAR(50) NOT NULL,
    description VARCHAR(500),
    status VARCHAR(20) DEFAULT 'pending' CHECK (status IN ('pending', 'reviewed', 'actioned', 'dismissed')),
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_reports_status ON reports(status, created_at DESC);
CREATE INDEX idx_reports_target ON reports(target_type, target_id);

-- ============================================================================
-- SEARCH HISTORY
-- ============================================================================

CREATE TABLE search_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE NOT NULL,
    query VARCHAR(255) NOT NULL,
    result_count INTEGER,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_search_history_user ON search_history(user_id, created_at DESC);

-- ============================================================================
-- DIRECT MESSAGES
-- ============================================================================

CREATE TABLE conversations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    type VARCHAR(20) DEFAULT 'direct' CHECK (type IN ('direct', 'group')),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE conversation_participants (
    conversation_id UUID REFERENCES conversations(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    joined_at TIMESTAMPTZ DEFAULT NOW(),
    last_read_at TIMESTAMPTZ,
    is_muted BOOLEAN DEFAULT FALSE,
    PRIMARY KEY (conversation_id, user_id)
);

CREATE INDEX idx_conversation_participants_user ON conversation_participants(user_id, conversation_id);

CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    conversation_id UUID REFERENCES conversations(id) ON DELETE CASCADE NOT NULL,
    sender_id UUID REFERENCES users(id) ON DELETE SET NULL,
    content VARCHAR(1000),
    message_type VARCHAR(20) DEFAULT 'text' CHECK (message_type IN ('text', 'video', 'image', 'sticker')),
    media_url TEXT,
    video_id UUID REFERENCES videos(id) ON DELETE SET NULL,
    is_deleted BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_messages_conversation ON messages(conversation_id, created_at DESC);

-- ============================================================================
-- FUNCTIONS & TRIGGERS (MINIMAL - ONLY LOW-FREQUENCY OPERATIONS)
-- ============================================================================

-- Auto-update timestamps
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_users_updated_at 
    BEFORE UPDATE ON users 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_profiles_updated_at 
    BEFORE UPDATE ON user_profiles 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_videos_updated_at 
    BEFORE UPDATE ON videos 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_comments_updated_at 
    BEFORE UPDATE ON comments 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_video_embeddings_updated_at 
    BEFORE UPDATE ON video_embeddings 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_embeddings_updated_at 
    BEFORE UPDATE ON user_embeddings 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_conversations_updated_at 
    BEFORE UPDATE ON conversations 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Auto-create profile and stats on user creation
CREATE OR REPLACE FUNCTION create_user_profile_and_stats()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO user_profiles (user_id) VALUES (NEW.id);
    INSERT INTO user_stats (user_id) VALUES (NEW.id);
    INSERT INTO user_features (user_id) VALUES (NEW.id);
    INSERT INTO user_embeddings (user_id) VALUES (NEW.id);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER create_user_related_records_trigger
    AFTER INSERT ON users
    FOR EACH ROW EXECUTE FUNCTION create_user_profile_and_stats();

-- Auto-create video stats and features on video creation
CREATE OR REPLACE FUNCTION create_video_related_records()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO video_stats (video_id) VALUES (NEW.id);
    INSERT INTO video_features (video_id) VALUES (NEW.id);
    INSERT INTO video_embeddings (video_id) VALUES (NEW.id);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER create_video_related_records_trigger
    AFTER INSERT ON videos
    FOR EACH ROW EXECUTE FUNCTION create_video_related_records();

-- Auto-create sound embeddings on sound creation
CREATE OR REPLACE FUNCTION create_sound_embeddings()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO sound_embeddings (sound_id) VALUES (NEW.id);
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER create_sound_embeddings_trigger
    AFTER INSERT ON sounds
    FOR EACH ROW EXECUTE FUNCTION create_sound_embeddings();

-- Auto-update variant total_segments and total_size when chunks are added
CREATE OR REPLACE FUNCTION update_variant_stats_on_chunk()
RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.status = 'ready' THEN
        UPDATE video_variants
        SET
            total_segments = (
                SELECT COUNT(*)
                FROM video_chunks
                WHERE variant_id = NEW.variant_id AND status = 'ready'
            ),
            total_size_bytes = (
                SELECT COALESCE(SUM(size_bytes), 0)
                FROM video_chunks
                WHERE variant_id = NEW.variant_id AND status = 'ready'
            )
        WHERE id = NEW.variant_id;
    ELSIF TG_OP = 'UPDATE' AND OLD.status != 'ready' AND NEW.status = 'ready' THEN
        UPDATE video_variants
        SET
            total_segments = total_segments + 1,
            total_size_bytes = total_size_bytes + NEW.size_bytes
        WHERE id = NEW.variant_id;
    ELSIF TG_OP = 'DELETE' AND OLD.status = 'ready' THEN
        UPDATE video_variants
        SET
            total_segments = GREATEST(0, total_segments - 1),
            total_size_bytes = GREATEST(0, total_size_bytes - OLD.size_bytes)
        WHERE id = OLD.variant_id;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    ELSE
        RETURN NEW;
    END IF;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_variant_stats_trigger
    AFTER INSERT OR UPDATE OR DELETE ON video_chunks
    FOR EACH ROW EXECUTE FUNCTION update_variant_stats_on_chunk();

-- ============================================================================
-- VIEWS
-- ============================================================================

CREATE VIEW video_feed_view AS
SELECT
    v.id,
    v.user_id,
    v.caption,
    v.dash_manifest_url,
    v.hls_manifest_url,
    v.thumbnail_url,
    v.duration_ms,
    v.width,
    v.height,
    v.sound_id,
    v.published_at,
    v.created_at,
    vs.view_count,
    vs.like_count,
    vs.comment_count,
    vs.share_count,
    u.username,
    up.display_name,
    up.avatar_url,
    up.is_verified,
    s.title AS sound_title,
    s.artist AS sound_artist
FROM videos v
JOIN video_stats vs ON v.id = vs.video_id
JOIN users u ON v.user_id = u.id
JOIN user_profiles up ON u.id = up.user_id
LEFT JOIN sounds s ON v.sound_id = s.id
WHERE v.status = 'published'
AND v.visibility = 'public';

CREATE VIEW user_profile_view AS
SELECT 
    u.id,
    u.username,
    u.status,
    u.created_at,
    up.display_name,
    up.bio,
    up.avatar_url,
    up.cover_url,
    up.website,
    up.location,
    up.is_verified,
    up.is_private,
    us.follower_count,
    us.following_count,
    us.video_count,
    us.total_likes
FROM users u
JOIN user_profiles up ON u.id = up.user_id
JOIN user_stats us ON u.id = us.user_id
WHERE u.status = 'active';

-- ============================================================================
-- SESSION & EVENT TRACKING
-- ============================================================================

-- Drop existing tables if they exist
DROP TABLE IF EXISTS tracking_events CASCADE;
DROP TABLE IF EXISTS tracking_sessions CASCADE;

-- Sessions table - stores client-generated session info
CREATE TABLE tracking_sessions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id TEXT NOT NULL UNIQUE,  -- CLIENT-GENERATED: SESSION-YYYYMMDD-HHMMSS-xxxxxxxx
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,

    -- Device & Client Info
    ip_address TEXT,
    user_agent TEXT,
    device_type TEXT,  -- mobile, tablet, desktop
    browser TEXT,
    os TEXT,

    -- Geolocation (from IP lookup)
    country TEXT,       -- ISO code (e.g., "US", "IN")
    country_name TEXT,  -- Full name (e.g., "United States", "India")
    city TEXT,
    region TEXT,        -- State/province name
    region_code TEXT,   -- State/province code
    latitude FLOAT8,
    longitude FLOAT8,
    timezone TEXT,

    -- Session Context
    first_page_url TEXT,
    referrer TEXT,
    utm_source TEXT,
    utm_medium TEXT,
    utm_campaign TEXT,

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_activity_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Status: active, expired, ended
    status TEXT NOT NULL DEFAULT 'active',

    -- Flexible metadata
    metadata JSONB DEFAULT '{}'
);

CREATE INDEX idx_tracking_sessions_session_id ON tracking_sessions(session_id);
CREATE INDEX idx_tracking_sessions_user_id ON tracking_sessions(user_id);
CREATE INDEX idx_tracking_sessions_created_at ON tracking_sessions(created_at DESC);
CREATE INDEX idx_tracking_sessions_last_activity ON tracking_sessions(last_activity_at DESC);
CREATE INDEX idx_tracking_sessions_status ON tracking_sessions(status);
CREATE INDEX idx_tracking_sessions_country ON tracking_sessions(country);
CREATE INDEX idx_tracking_sessions_city ON tracking_sessions(city);

-- Events table - stores all tracked events
CREATE TABLE tracking_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    session_id TEXT NOT NULL,  -- Links to tracking_sessions.session_id
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,

    -- Event identification
    event_name TEXT NOT NULL,      -- page_view, button_click, form_submit, etc.
    event_category TEXT NOT NULL,  -- navigation, engagement, conversion, error, system

    -- Context
    page_url TEXT NOT NULL,
    page_title TEXT,
    element_id TEXT,       -- for click events
    element_class TEXT,

    -- User info (denormalized for analytics queries)
    user_phone TEXT,
    user_email TEXT,

    -- Event data - flexible properties
    properties JSONB DEFAULT '{}',

    -- Timestamp
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tracking_events_session_id ON tracking_events(session_id);
CREATE INDEX idx_tracking_events_user_id ON tracking_events(user_id);
CREATE INDEX idx_tracking_events_event_name ON tracking_events(event_name);
CREATE INDEX idx_tracking_events_event_category ON tracking_events(event_category);
CREATE INDEX idx_tracking_events_created_at ON tracking_events(created_at DESC);
CREATE INDEX idx_tracking_events_properties ON tracking_events USING GIN(properties);
CREATE INDEX idx_tracking_events_page_url ON tracking_events(page_url);

-- Trigger to update last_activity_at on sessions when events are added
CREATE OR REPLACE FUNCTION update_session_activity_on_event()
RETURNS TRIGGER AS $$
BEGIN
    UPDATE tracking_sessions
    SET last_activity_at = NOW()
    WHERE session_id = NEW.session_id;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_session_activity_trigger
    AFTER INSERT ON tracking_events
    FOR EACH ROW EXECUTE FUNCTION update_session_activity_on_event();

-- ============================================================================
-- SYSTEM USER
-- ============================================================================

INSERT INTO users (id, username, email, password_hash, status)
VALUES ('00000000-0000-0000-0000-000000000000', 'system', 'system@internal', 'not_a_real_hash', 'active');

UPDATE user_profiles
SET display_name = 'System', bio = 'System account'
WHERE user_id = '00000000-0000-0000-0000-000000000000';