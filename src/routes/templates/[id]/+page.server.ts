import { db, categories, prompts } from '$lib/server/db';
import { eq } from 'drizzle-orm';
import type { PageServerLoad } from './$types';
import { error } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ params }) => {
	const allCategories = db.select().from(categories).all();
	const id = params.id;

	if (!id) throw error(400, 'Invalid ID');

	const prompt = db.select().from(prompts).where(eq(prompts.id, id)).get();
	if (!prompt) throw error(404, 'Prompt template not found');

	return {
		prompt: {
			...prompt,
			category: allCategories.find(c => c.id === prompt.categoryId)
		}
	};
};
