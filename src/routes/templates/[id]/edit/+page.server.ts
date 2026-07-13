import { db, categories, prompts } from '$lib/server/db';
import { eq } from 'drizzle-orm';
import type { PageServerLoad, Actions } from './$types';
import { error, redirect } from '@sveltejs/kit';
import { validatePromptTemplate } from '$lib/utils';

export const load: PageServerLoad = async ({ params }) => {
	const allCategories = db.select().from(categories).all();
	const id = params.id;

	if (!id) throw error(400, 'Invalid ID');

	const prompt = db.select().from(prompts).where(eq(prompts.id, id)).get();
	if (!prompt) throw error(404, 'Prompt template not found');

	return {
		categories: allCategories,
		prompt
	};
};

export const actions: Actions = {
	default: async ({ params, request }) => {
		const id = params.id;
		if (!id) throw error(400, 'Invalid ID');

		const data = await request.formData();
		const title = data.get('title')?.toString().trim();
		const description = data.get('description')?.toString().trim() || null;
		const categoryId = data.get('categoryId')?.toString() || null;
		const content = data.get('content')?.toString() || '';

		if (!title || !content) {
			throw error(400, 'Title and content are required');
		}

		const validation = validatePromptTemplate(content);
		if (!validation.isValid) {
			throw error(400, validation.error || 'Invalid template format');
		}

		db.update(prompts)
			.set({ title, description, categoryId, content })
			.where(eq(prompts.id, id))
			.run();

		throw redirect(303, '/templates');
	}
};
