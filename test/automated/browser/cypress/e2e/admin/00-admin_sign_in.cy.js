/*
Signing in to the admin the way a person does: through the sign-in page, not
with an Authorization header like the other admin specs.
*/

import { setup } from '../../support/setup.js';
import filterTests from '../../support/filterTests';

setup();

filterTests(['desktop', 'mobile'], () => {
	describe('Admin sign-in', () => {
		// Requests other specs make with Basic Auth leave a session behind.
		beforeEach(() => cy.clearCookies());

		it('Leads from an admin page to the sign-in page and back', () => {
			cy.visit('http://localhost:8080/admin/logs/');
			cy.location('pathname').should('eq', '/admin/login/');

			cy.get('input[name="password"]').type('wrong{enter}');
			cy.get('[role="alert"]').should(
				'contain',
				'That is not the admin password',
			);

			cy.get('input[name="password"]').clear().type('abc123{enter}');
			cy.location('pathname').should('eq', '/admin/logs/');
			cy.get('#admin-page').should('exist');
		});

		it('Asks for the password over the page when the session ends', () => {
			cy.visit('http://localhost:8080/admin/login/');
			cy.get('input[name="password"]').type('abc123{enter}');
			cy.location('pathname').should('eq', '/admin/');
			cy.get('.online-status-indicator').should('exist');

			cy.clearCookies();
			cy.get('.ant-modal input[name="password"]', { timeout: 20000 }).type(
				'abc123{enter}',
			);
			cy.get('.ant-modal input[name="password"]').should('not.exist');
			cy.get('#admin-page').should('exist');
		});

		it('Signs out', () => {
			cy.visit('http://localhost:8080/admin/login/');
			cy.get('input[name="password"]').type('abc123{enter}');
			cy.location('pathname').should('eq', '/admin/');
			// Phones keep it in the menu.
			cy.get('[data-testid="admin-nav"]')
				.parent()
				.contains('button', 'Sign out')
				.click({ force: true });
			cy.location('pathname').should('eq', '/admin/login/');
			cy.visit('http://localhost:8080/admin/');
			cy.location('pathname').should('eq', '/admin/login/');
		});
	});
});
