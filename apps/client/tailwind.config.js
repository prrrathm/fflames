/** @type {import('tailwindcss').Config} */
module.exports = {
	content: [
		"./templates/**/*.html",
		"./static/**/*.js"
	],
	theme: {
		extend: {
			colors: {
				primary: "#667eea",
				secondary: "#764ba2",
			},
		},
	},
	plugins: [],
};
