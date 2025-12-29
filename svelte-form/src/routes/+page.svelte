<script>
	let name = "";
	let email = "";
	let message = "";

	async function submitForm() {
		try {
			const res = await fetch("http://localhost:8080/submit", {
				method: "POST",
				headers: { "Content-Type": "application/json" },
				body: JSON.stringify({ name, email })
			});

			if (!res.ok) throw new Error("Submission failed");

			const data = await res.json();
			message = data.message;

			// Clear form
			name = "";
			email = "";
		} catch (err) {
			message = err.message;
		}
	}
</script>

<main>
	<h1>Submit Your Data</h1>
	<form on:submit|preventDefault={submitForm}>
		<label>
			Name:
			<input type="text" bind:value={name} required />
		</label>
		<br/>
		<label>
			Email:
			<input type="email" bind:value={email} required />
		</label>
		<br/>
		<button type="submit">Submit</button>
	</form>

	{#if message}
		<p>{message}</p>
	{/if}
</main>

<style>
	main {
		padding: 2rem;
		font-family: sans-serif;
	}
	label {
		display: block;
		margin: 0.5rem 0;
	}
	button {
		margin-top: 1rem;
		padding: 0.5rem 1rem;
	}
</style>
