// Applies the theme chosen in the account menu, or the system appearance, before the first paint so the page never flashes the other mode
const darkQuery = matchMedia('(prefers-color-scheme: dark)');
const applyTheme = () => {
	const theme = localStorage.getItem('theme');
	document.documentElement.classList.toggle('dark', theme ? theme === 'dark' : darkQuery.matches);
};
applyTheme();
darkQuery.addEventListener('change', applyTheme);
