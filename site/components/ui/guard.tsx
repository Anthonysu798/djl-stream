'use client';

import { Component, type ReactNode } from 'react';
import { Button } from './button';

type Props = { children: ReactNode };

// Around every demo, so that one that fails can't take the page with it.
export class Guard extends Component<Props, { failed: boolean }> {
  state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  render() {
    if (!this.state.failed) return this.props.children;
    return (
      <div role="alert" className="flex flex-wrap items-center gap-x-5 gap-y-3 border-y py-5">
        <p className="text-text-2">
          Something in this demo went wrong. The rest of the page works.
        </p>
        <Button variant="secondary" onClick={() => this.setState({ failed: false })}>
          Start it again
        </Button>
      </div>
    );
  }
}
