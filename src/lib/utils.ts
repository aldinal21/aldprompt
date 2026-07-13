export type ToastType = 'success' | 'error' | 'info';

export interface ToastMessage {
	id: string;
	message: string;
	type: ToastType;
}

export function parseVariables(content: string): { name: string; type: string; raw: string }[] {
	const matches = content.matchAll(/\{\{([^}]+)\}\}/g);
	const vars: { name: string; type: string; raw: string }[] = [];
	const seen = new Set<string>();

	for (const match of matches) {
		const raw = match[0];
		const inner = match[1].trim();
		if (!inner) continue;

		let name = inner;
		let type = 'line';

		if (inner.includes(':')) {
			const parts = inner.split(':');
			name = parts[0].trim();
			type = parts.slice(1).join(':').trim();
		}

		// Normalize type aliases
		if (['text', 'textarea', 'paragraph'].includes(type)) {
			type = 'text';
		} else {
			type = 'line';
		}

		const key = `${name}:${type}`;
		if (!seen.has(key)) {
			seen.add(key);
			vars.push({ name, type, raw });
		}
	}
	return vars;
}

export function validatePromptTemplate(content: string): { isValid: boolean; error?: string } {
	// 1. Balanced braces check
	let openCount = 0;
	for (let i = 0; i < content.length; i++) {
		if (content[i] === '{' && content[i + 1] === '{') {
			openCount++;
			i++;
		} else if (content[i] === '}' && content[i + 1] === '}') {
			openCount--;
			i++;
			if (openCount < 0) {
				return { isValid: false, error: 'Unbalanced braces: closing braces without opening braces' };
			}
		}
	}
	if (openCount !== 0) {
		return { isValid: false, error: 'Unbalanced braces: opening braces not closed' };
	}

	// 2. Empty variable check
	const emptyVarMatch = content.match(/\{\{\s*\}\}/);
	if (emptyVarMatch) {
		return { isValid: false, error: 'Empty variable {{}} is not allowed' };
	}

	// 3. Type conflict check
	const matches = content.matchAll(/\{\{([^}]+)\}\}/g);
	const varTypes = new Map<string, string>();

	for (const match of matches) {
		const inner = match[1].trim();
		if (!inner) {
			return { isValid: false, error: 'Empty variable is not allowed' };
		}

		let name = inner;
		let type = 'line';

		if (inner.includes(':')) {
			const parts = inner.split(':');
			name = parts[0].trim();
			type = parts.slice(1).join(':').trim();
		}

		// Normalize type aliases
		if (['text', 'textarea', 'paragraph'].includes(type)) {
			type = 'text';
		} else {
			type = 'line';
		}

		if (varTypes.has(name) && varTypes.get(name) !== type) {
			return {
				isValid: false,
				error: `Conflict: variable "${name}" is used as both "line" and "text" types`
			};
		}
		varTypes.set(name, type);
	}

	return { isValid: true };
}
