/** @type {import('./$types').PageLoad} */
export async function load({ fetch, params }) {
	try {
		const res = await fetch(`/api/projects/${encodeURIComponent(params.slug)}`);

		if (res.status === 404) {
			return { project: null, error: 'This project or demo could not be found.' };
		}

		if (!res.ok) {
			throw new Error(`Failed to fetch project (${res.status})`);
		}

		const project = await res.json();
		return { project, error: null };
	} catch (e) {
		console.error(e);
		return {
			project: null,
			error: 'Could not load this project. Is the backend server running?'
		};
	}
}
