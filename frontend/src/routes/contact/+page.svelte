<script>
	let { data } = $props();

	let name = $state('');
	let email = $state('');
	let message = $state('');
	let status = $state('idle'); // 'idle' | 'submitting' | 'success' | 'error'
	let statusMessage = $state('');

	async function handleSubmit(event) {
		event.preventDefault();
		status = 'submitting';
		statusMessage = 'Sending...';

		try {
			const res = await fetch('/api/contact', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ name, email, message })
			});

			if (res.ok) {
				status = 'success';
				statusMessage = 'Message sent successfully! Thank you.';
				name = '';
				email = '';
				message = '';
			} else {
				const errBody = await res.json().catch(() => null);
				status = 'error';
				statusMessage = errBody?.error ?? `An error occurred (${res.status}). Please try again.`;
			}
		} catch (e) {
			status = 'error';
			statusMessage = 'A network error occurred. Please check your connection and try again.';
			console.error(e);
		}
	}
</script>

<svelte:head>
	<title>{data.site.name} — Contact</title>
	<meta name="description" content="Get in touch through the contact form." />
</svelte:head>

<section class="contact">
	<h1>Contact</h1>
	<p>Have a question or want to talk tech? Send a message below.</p>

	<form onsubmit={handleSubmit}>
		<div class="form-group">
			<label for="name">Name</label>
			<input type="text" id="name" bind:value={name} required disabled={status === 'submitting'} />
		</div>
		<div class="form-group">
			<label for="email">Email</label>
			<input
				type="email"
				id="email"
				bind:value={email}
				required
				disabled={status === 'submitting'}
			/>
		</div>
		<div class="form-group">
			<label for="message">Message</label>
			<textarea
				id="message"
				rows="6"
				bind:value={message}
				required
				disabled={status === 'submitting'}
			></textarea>
		</div>
		<button type="submit" class="btn" disabled={status === 'submitting'}>
			{status === 'submitting' ? 'Sending...' : 'Send Message'}
		</button>
	</form>

	{#if statusMessage}
		<p class="notice {status === 'success' ? 'success' : status === 'error' ? 'error' : ''}">
			{statusMessage}
		</p>
	{/if}
</section>

<style>
	.contact {
		max-width: 640px;
	}

	.form-group {
		margin-bottom: 1.25rem;
	}

	label {
		display: block;
		margin-bottom: 0.4rem;
		font-weight: 500;
	}

	input,
	textarea {
		width: 100%;
		padding: 0.7rem 0.8rem;
		border: 1px solid var(--border);
		border-radius: 6px;
		font-size: 1rem;
		font-family: inherit;
		background: var(--surface);
		color: var(--text);
	}

	input:focus,
	textarea:focus {
		outline: none;
		border-color: var(--accent);
		box-shadow: 0 0 0 2px rgba(0, 112, 243, 0.18);
	}
</style>
