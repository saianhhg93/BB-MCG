CREATE INDEX idx_auction_bids_bidder_id ON player.auction_bids USING btree (bidder_id);

CREATE INDEX idx_blocks_blocked_id ON player.blocks USING btree (blocked_id);

CREATE INDEX idx_brotherhoods_leader_id ON player.brotherhoods USING btree (leader_id);

CREATE INDEX idx_chat_mutes_muted_by_cid ON player.chat_mutes USING btree (muted_by_cid);

CREATE INDEX idx_gm_reports_character_id ON player.gm_reports USING btree (character_id);

CREATE INDEX idx_guild_applications_character_id ON player.guild_applications USING btree (character_id);

CREATE INDEX idx_guild_applications_processed_by ON player.guild_applications USING btree (processed_by);

CREATE INDEX idx_guild_logs_actor_id ON player.guild_logs USING btree (actor_id);

CREATE INDEX idx_guild_logs_target_id ON player.guild_logs USING btree (target_id);

CREATE INDEX idx_guild_warehouse_deposited_by ON player.guild_warehouse USING btree (deposited_by);

CREATE INDEX idx_mails_sender_id ON player.mails USING btree (sender_id);

CREATE INDEX idx_pet_arena_battles_winner_id ON player.pet_arena_battles USING btree (winner_id);

CREATE INDEX idx_pet_arena_rankings_pet_id ON player.pet_arena_rankings USING btree (pet_id);

CREATE INDEX idx_trade_items_player_id ON player.trade_items USING btree (player_id);

CREATE INDEX idx_trade_sessions_player1_id ON player.trade_sessions USING btree (player1_id);

CREATE INDEX idx_trade_sessions_player2_id ON player.trade_sessions USING btree (player2_id);
