<script lang="ts">
	import type { PageData } from './$types';
	import { invalidateAll } from '$app/navigation';
	import { addToast } from '$lib/toastStore';

	let { data }: { data: PageData } = $props();

	let name = $state('');
	let color = $state('#588157');
	let icon = $state('📁');
	let confirmDeleteId = $state<string | null>(null);

	async function handleSubmit(e: Event) {
		e.preventDefault();
		if (!name.trim()) {
			addToast('Category name is required', 'error');
			return;
		}

		const formData = new FormData();
		formData.append('name', name);
		formData.append('color', color);
		formData.append('icon', icon);

		const response = await fetch('?/createCategory', {
			method: 'POST',
			body: formData
		});

		if (response.ok) {
			addToast('Category created successfully', 'success');
			name = '';
			color = '#588157';
			icon = '📁';
			await invalidateAll();
		} else {
			addToast('Failed to create category', 'error');
		}
	}

	async function deleteCategory(id: string) {
		const formData = new FormData();
		formData.append('id', id);

		const response = await fetch('?/deleteCategory', {
			method: 'POST',
			body: formData
		});

		if (response.ok) {
			addToast('Category deleted successfully', 'success');
			confirmDeleteId = null;
			await invalidateAll();
		} else {
			addToast('Failed to delete category', 'error');
		}
	}
</script>

<div class="space-y-8">
	<div>
		<h1 class="text-3xl font-bold text-slate-900 dark:text-slate-100 tracking-tight">Category Manager</h1>
		<p class="text-slate-500 dark:text-slate-400 mt-1">Organize your templates with custom names, colors, and icons.</p>
	</div>

	<div class="grid grid-cols-1 lg:grid-cols-3 gap-8 items-start">
		<!-- Create Category Form -->
		<div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm space-y-4 transition-colors">
			<h2 class="text-lg font-bold text-slate-950 dark:text-slate-50">Create New Category</h2>
			<form onsubmit={handleSubmit} class="space-y-4">
				<div>
					<label for="name" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">Name</label>
					<input
						type="text"
						id="name"
						bind:value={name}
						placeholder="e.g. Development, Marketing"
						class="mt-1 block w-full px-3.5 py-2 border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-sm"
					/>
				</div>

				<div class="grid grid-cols-2 gap-4">
					<div>
						<label for="color" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">Color</label>
						<div class="flex items-center gap-2 mt-1">
							<input
								type="color"
								id="color"
								bind:value={color}
								class="h-9 w-12 border border-slate-200 dark:border-slate-800 rounded cursor-pointer bg-white dark:bg-slate-950"
							/>
							<span class="text-xs font-mono text-slate-500 uppercase">{color}</span>
						</div>
					</div>

					<div>
						<label for="icon" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">Icon (Emoji)</label>
						<input
							type="text"
							id="icon"
							bind:value={icon}
							placeholder="e.g. 💻, 📢, ✍️"
							class="mt-1 block w-full px-3.5 py-2 border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-sm text-center"
						/>
					</div>
				</div>

				<button
					type="submit"
					class="w-full py-2 bg-primary-medium hover:bg-primary-dark text-white font-medium rounded-lg text-sm transition-colors cursor-pointer"
				>
					Add Category
				</button>
			</form>
		</div>

		<!-- Category List -->
		<div class="lg:col-span-2 bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden transition-colors">
			<table class="min-w-full divide-y divide-slate-100 dark:divide-slate-800">
				<thead class="bg-slate-50 dark:bg-slate-950">
					<tr>
						<th class="px-6 py-3.5 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Icon</th>
						<th class="px-6 py-3.5 text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Name</th>
						<th class="px-6 py-3.5 class text-left text-xs font-semibold text-slate-500 uppercase tracking-wider">Color Code</th>
						<th class="px-6 py-3.5"></th>
					</tr>
				</thead>
				<tbody class="divide-y divide-slate-150 dark:divide-slate-800 bg-white dark:bg-slate-900 transition-colors">
					{#each data.categories as cat (cat.id)}
						<tr class="hover:bg-slate-50/50 dark:hover:bg-slate-950/20 transition-colors">
							<td class="px-6 py-4 whitespace-nowrap text-lg">{cat.icon}</td>
							<td class="px-6 py-4 whitespace-nowrap font-medium text-slate-900 dark:text-slate-100">
								<span
									class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold border"
									style="background-color: {cat.color}15; border-color: {cat.color}35; color: {cat.color}"
								>
									{cat.name}
								</span>
							</td>
							<td class="px-6 py-4 whitespace-nowrap text-sm font-mono text-slate-500 dark:text-slate-400 uppercase">
								{cat.color}
							</td>
							<td class="px-6 py-4 whitespace-nowrap text-right text-sm">
								{#if confirmDeleteId === cat.id}
									<div class="inline-flex items-center gap-1 bg-rose-50 dark:bg-rose-950/20 border border-rose-200 dark:border-rose-900/50 rounded-lg p-1">
										<button
											onclick={() => deleteCategory(cat.id)}
											class="px-2 py-0.5 bg-rose-600 hover:bg-rose-700 text-white text-xs font-semibold rounded"
										>
											Confirm
										</button>
										<button
											onclick={() => confirmDeleteId = null}
											class="px-2 py-0.5 text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 text-xs font-medium rounded"
										>
											Cancel
										</button>
									</div>
								{:else}
									<button
										onclick={() => confirmDeleteId = cat.id}
										class="text-rose-600 dark:text-rose-400 hover:text-rose-900 dark:hover:text-rose-300 font-semibold text-xs border border-rose-200 dark:border-rose-900/50 hover:bg-rose-50 dark:hover:bg-rose-950/30 px-3 py-1.5 rounded-lg transition-all"
									>
										Delete
									</button>
								{/if}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</div>
</div>
