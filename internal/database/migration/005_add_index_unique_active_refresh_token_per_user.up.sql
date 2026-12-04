create unique index unique_active_refresh_token_per_user
    on tokens (user_id) where state = 'on';