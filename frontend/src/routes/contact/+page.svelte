<script>
  let formData = {
    name: '',
    email: '',
    message: ''
  };
  let status = ''; // idle | submitting | success | error
  let statusMessage = '';

  async function handleSubmit() {
    status = 'submitting';
    statusMessage = 'Sending...';
    try {
      const res = await fetch('http://localhost:8080/api/contact', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(formData)
      });

      if (res.ok) {
        status = 'success';
        statusMessage = 'Message sent successfully! Thank you.';
        formData = { name: '', email: '', message: '' }; // Reset form
      } else {
        status = 'error';
        statusMessage = `An error occurred: ${res.statusText}. Please try again.`;
      }
    } catch (e) {
      status = 'error';
      statusMessage = 'A network error occurred. Please check your connection and try again.';
      console.error(e);
    }
  }
</script>

<svelte:head>
  <title>Contact Me</title>
  <meta name="description" content="Get in touch with me through the contact form." />
</svelte:head>

<section>
  <h1>Contact Me</h1>
  <p>Have a question or want to work together? Fill out the form below to get in touch.</p>

  <form on:submit|preventDefault={handleSubmit}>
    <div class="form-group">
      <label for="name">Name</label>
      <input type="text" id="name" bind:value={formData.name} required disabled={status === 'submitting'} />
    </div>
    <div class="form-group">
      <label for="email">Email</label>
      <input type="email" id="email" bind:value={formData.email} required disabled={status === 'submitting'} />
    </div>
    <div class="form-group">
      <label for="message">Message</label>
      <textarea id="message" rows="6" bind:value={formData.message} required disabled={status === 'submitting'}></textarea>
    </div>
    <button type="submit" disabled={status === 'submitting'}>
      {#if status === 'submitting'}
        Sending...
      {:else}
        Send Message
      {/if}
    </button>
  </form>

  {#if statusMessage}
    <p class="status-message {status}">{statusMessage}</p>
  {/if}
</section>

<style>
  h1 {
    color: #0070f3;
    border-bottom: 2px solid #eaeaea;
    padding-bottom: 0.5rem;
    margin-bottom: 1.5rem;
  }

  .form-group {
    margin-bottom: 1.5rem;
  }

  label {
    display: block;
    margin-bottom: 0.5rem;
    font-weight: 500;
  }

  input, textarea {
    width: 100%;
    padding: 0.75rem;
    border: 1px solid #ccc;
    border-radius: 4px;
    font-size: 1rem;
    box-sizing: border-box; /* Ensures padding doesn't affect width */
  }

  input:focus, textarea:focus {
    outline: none;
    border-color: #0070f3;
    box-shadow: 0 0 0 2px rgba(0, 112, 243, 0.2);
  }

  button {
    background-color: #0070f3;
    color: white;
    padding: 0.75rem 1.5rem;
    border: none;
    border-radius: 4px;
    font-size: 1rem;
    font-weight: 500;
    cursor: pointer;
    transition: background-color 0.2s;
  }

  button:hover:not(:disabled) {
    background-color: #005bb5;
  }

  button:disabled {
    background-color: #a0a0a0;
    cursor: not-allowed;
  }

  .status-message {
    margin-top: 1.5rem;
    padding: 1rem;
    border-radius: 4px;
  }

  .status-message.success {
    color: #2f855a;
    background-color: #f0fff4;
    border: 1px solid #9ae6b4;
  }

  .status-message.error {
    color: #e53e3e;
    background-color: #fff5f5;
    border: 1px solid #fc8181;
  }
</style>
