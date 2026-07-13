import { sqliteTable, text } from 'drizzle-orm/sqlite-core';

export const categories = sqliteTable('categories', {
	id: text('id').primaryKey().$defaultFn(() => crypto.randomUUID()),
	name: text('name').notNull(),
	color: text('color').notNull(),
	icon: text('icon').notNull()
});

export const prompts = sqliteTable('prompts', {
	id: text('id').primaryKey().$defaultFn(() => crypto.randomUUID()),
	title: text('title').notNull(),
	description: text('description'),
	content: text('content').notNull(),
	categoryId: text('category_id').references(() => categories.id, { onDelete: 'cascade' }),
	createdAt: text('created_at').$defaultFn(() => new Date().toISOString())
});

export type Category = typeof categories.$inferSelect;
export type Prompt = typeof prompts.$inferSelect;
