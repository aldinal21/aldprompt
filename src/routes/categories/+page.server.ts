import { db, categories, prompts } from '$lib/server/db';
import { eq } from 'drizzle-orm';
import type { PageServerLoad, Actions } from './$types';
import { error } from '@sveltejs/kit';

export const load: PageServerLoad = async () => {
	const allCategories = db.select().from(categories).all();
	return {
		categories: allCategories
	};
};

export const actions: Actions = {
	createCategory: async ({ request }) => {
		const data = await request.formData();
		const name = data.get('name')?.toString().trim();
		const color = data.get('color')?.toString().trim();
		const icon = data.get('icon')?.toString().trim();

		if (!name || !color || !icon) {
			throw error(400, 'Missing required fields');
		}

		db.insert(categories).values({ name, color, icon }).run();
		return { success: true };
	},

	deleteCategory: async ({ request }) => {
		const data = await request.formData();
		const id = data.get('id')?.toString();
		if (!id) throw error(400, 'Invalid ID');

		db.delete(categories).where(eq(categories.id, id)).run();
		return { success: true };
	}
};
