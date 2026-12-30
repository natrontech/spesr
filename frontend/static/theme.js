// Applies the theme chosen in the account menu, or the system appearance, before the first paint so the page never flashes the other mode
const darkQuery = matchMedia('(prefers-color-scheme: dark)');
const applyTheme = () => {
	const theme = localStorage.getItem('theme');
	const dark = theme ? theme === 'dark' : darkQuery.matches;
	document.documentElement.classList.toggle('dark', dark);
	// Phones color the status bar of the installed app like the page's surface
	document.querySelector('meta[name="theme-color"]').content = dark ? '#0d0d0d' : '#fefefe';
};
applyTheme();
darkQuery.addEventListener('change', applyTheme);
// The account menu sends this after it stored another theme
addEventListener('themechange', applyTheme);
