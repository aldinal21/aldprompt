<script lang="ts">
	import { toasts, removeToast } from '$lib/toastStore';
</script>

<div class="fixed bottom-4 right-4 z-50 flex flex-col gap-2 max-w-sm w-full pointer-events-none">
	{#each $toasts as toast (toast.id)}
		<div
			class="pointer-events-auto flex items-center justify-between p-4 rounded-lg shadow-lg border text-sm font-medium transition-all duration-300 transform translate-y-0"
			class:bg-emerald-50={toast.type === 'success'}
			class:text-emerald-800={toast.type === 'success'}
			class:border-emerald-200={toast.type === 'success'}
			class:bg-rose-50={toast.type === 'error'}
			class:text-rose-800={toast.type === 'error'}
			class:border-rose-200={toast.type === 'error'}
			class:bg-slate-50={toast.type === 'info'}
			class:text-slate-800={toast.type === 'info'}
			class:border-slate-200={toast.type === 'info'}
		>
			<div class="flex items-center gap-2">
				{#if toast.type === 'success'}
					<svg class="h-5 w-5 text-emerald-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
					</svg>
				{:else if toast.type === 'error'}
					<svg class="h-5 w-5 text-rose-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z" />
					</svg>
				{:else}
					<svg class="h-5 w-5 text-slate-500" fill="none" viewBox="0 0 24 24" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
					</svg>
				{/if}
				<span>{toast.message}</span>
			</div>
			<button
				onclick={() => removeToast(toast.id)}
				class="ml-4 text-slate-400 hover:text-slate-600 transition-colors"
			>
				<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
				</svg>
			</button>
		</div>
	{/each}
</div>
