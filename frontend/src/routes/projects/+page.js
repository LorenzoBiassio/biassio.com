/** @type {import('./$types').PageLoad} */
export async function load({ fetch }) {
	try {
		const res = await fetch('/api/projects');
		if (!res.ok) {
			throw new Error(`Failed to fetch projects (${res.status})`);
		}
		const projects = await res.json();
		return { projects, error: null };
	} catch (e) {
		console.error(e);
		return {
			projects: [],
			error: 'Could not load projects. Is the backend server running?'
		};
	}
}
