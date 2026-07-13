import { drizzle } from 'drizzle-orm/better-sqlite3';
import Database from 'better-sqlite3';
import * as schema from './schema';

// ponytail: fallback to process.env for Node CLI compatibility (like seed / migrations)
let dbUrl: string | undefined;

if (typeof process !== 'undefined' && process.env.DATABASE_URL) {
	dbUrl = process.env.DATABASE_URL;
} else {
	// Dynamically import SvelteKit dynamic environment variables to avoid load crashes in raw Node scripts
	const { env } = await import('$env/dynamic/private');
	dbUrl = env.DATABASE_URL;
}

if (!dbUrl) {
	throw new Error('DATABASE_URL is not defined in environment variables');
}

const client = new Database(dbUrl);

export const db = drizzle(client, { schema });
export * from './schema';
