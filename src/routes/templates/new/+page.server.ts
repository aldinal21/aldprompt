import { db, categories, prompts } from '$lib/server/db';
import type { PageServerLoad, Actions } from './$types';
import { error, redirect } from '@sveltejs/kit';
import { validatePromptTemplate } from '$lib/utils';

export const load: PageServerLoad = async () => {
	const allCategories = db.select().from(categories).all();
	return {
		categories: allCategories
	};
};

export const actions: Actions = {
	default: async ({ request }) => {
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

		db.insert(prompts)
			.values({ title, description, categoryId, content })
			.run();

		throw redirect(303, '/templates');
	}
};
