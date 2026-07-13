import { db, categories, prompts } from '$lib/server/db';
import { eq } from 'drizzle-orm';
import type { PageServerLoad } from './$types';
import { error } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ params }) => {
	const id = params.id;
	if (!id) throw error(400, 'Invalid ID');

	const prompt = db.select().from(prompts).where(eq(prompts.id, id)).get();
	if (!prompt) throw error(404, 'Prompt template not found');

	const category = prompt.categoryId
		? db.select().from(categories).where(eq(categories.id, prompt.categoryId)).get()
		: null;

	return {
		prompt: {
			...prompt,
			category
		}
	};
};
