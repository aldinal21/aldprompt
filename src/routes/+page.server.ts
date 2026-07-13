import { db, categories, prompts } from '$lib/server/db';
import { desc, like, or } from 'drizzle-orm';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = async () => {
	const allPrompts = db.select().from(prompts).orderBy(desc(prompts.createdAt)).all();
	const allCategories = db.select().from(categories).all();
	
	const totalTemplates = allPrompts.length;
	const activeCategories = new Set(allPrompts.map(p => p.categoryId).filter(Boolean)).size;

	let totalVariables = 0;
	allPrompts.forEach(p => {
		const matches = p.content.match(/\{\{([^}]+)\}\}/g);
		if (matches) {
			const uniqueInPrompt = new Set(matches.map(m => m.replace(/\{\{|\}\}/g, '').trim().split(':')[0].trim()));
			totalVariables += uniqueInPrompt.size;
		}
	});

	return {
		stats: {
			totalTemplates,
			activeCategories,
			totalVariables
		}
	};
};
