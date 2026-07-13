import { db, categories, prompts } from './src/lib/server/db/index.js';
import dotenv from 'dotenv';
import Database from 'better-sqlite3';
import { drizzle } from 'drizzle-orm/better-sqlite3';
import * as schema from './src/lib/server/db/schema.js';

dotenv.config();

if (!process.env.DATABASE_URL) {
	console.error('DATABASE_URL not set in .env');
	process.exit(1);
}

const client = new Database(process.env.DATABASE_URL);
const seedDb = drizzle(client, { schema });

async function seed() {
	console.log('Seeding db...');
	
	// Clean first
	seedDb.delete(schema.prompts).run();
	seedDb.delete(schema.categories).run();

	const cats = [
		{ name: 'Coding', color: '#6366f1', icon: '💻' },
		{ name: 'Writing', color: '#ec4899', icon: '✍️' },
		{ name: 'Marketing', color: '#10b981', icon: '📈' },
		{ name: 'Design', color: '#f59e0b', icon: '🎨' }
	];

	const insertedCats = [];
	for (const cat of cats) {
		const res = seedDb.insert(schema.categories).values(cat).returning().get();
		insertedCats.push(res);
	}

	const codingCat = insertedCats.find(c => c.name === 'Coding');
	const writingCat = insertedCats.find(c => c.name === 'Writing');

	const seedPrompts = [
		{
			title: 'Refactor Typescript Code',
			description: 'Standard refactor prompt for code optimization',
			categoryId: codingCat?.id || null,
			content: 'Refactor this Typescript function to be cleaner and more efficient:\n\n```typescript\n{{code}}\n```'
		},
		{
			title: 'Draft Newsletter',
			description: 'Create draft copy for weekly subscribers',
			categoryId: writingCat?.id || null,
			content: 'Write a weekly newsletter for {{audience}} about {{topic}}.'
		}
	];

	for (const prompt of seedPrompts) {
		seedDb.insert(schema.prompts).values(prompt).run();
	}

	console.log('Seed completed successfully!');
}

seed().catch(err => {
	console.error(err);
	process.exit(1);
});
