import { db, categories, prompts } from '$lib/server/db';
import { desc, like, or, eq } from 'drizzle-orm';
import type { PageServerLoad, Actions } from './$types';
import { error } from '@sveltejs/kit';

export const load: PageServerLoad = async ({ url }) => {
	const search = url.searchParams.get('q') || '';
	const categoryId = url.searchParams.get('category') || null;

	const allCategories = db.select().from(categories).all();

	let allPrompts = db.select().from(prompts).orderBy(desc(prompts.createdAt)).all();

	if (search) {
		const s = search.toLowerCase();
		allPrompts = allPrompts.filter(p => 
			p.title.toLowerCase().includes(s) || 
			(p.description && p.description.toLowerCase().includes(s))
		);
	}
	if (categoryId) {
		allPrompts = allPrompts.filter(p => p.categoryId === categoryId);
	}

	return {
		prompts: allPrompts.map(p => ({
			...p,
			category: allCategories.find(c => c.id === p.categoryId)
		})),
		categories: allCategories,
		search,
		selectedCategory: categoryId
	};
};

export const actions: Actions = {
	deletePrompt: async ({ request }) => {
		const data = await request.formData();
		const id = data.get('id')?.toString();
		if (!id) throw error(400, 'Invalid ID');

		db.delete(prompts).where(eq(prompts.id, id)).run();
		return { success: true };
	}
};
