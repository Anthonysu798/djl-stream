import React, { FC, memo, useCallback, useEffect, useId, useRef, useState } from 'react';
import { useAtom, useAtomValue } from 'jotai';
import sanitizeHtml from 'sanitize-html';
import Graphemer from 'graphemer';
import { ArrowUp02Icon, Sent02Icon, SmileIcon, SquareLock02Icon } from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../utils/i18n';
import dynamic from 'next/dynamic';
import classNames from 'classnames';
import ContentEditable from './ContentEditable';
import { CharacterMeter } from './CharacterMeter';
import { PickerLoading } from './PickerLoading';
import { CustomEmoji, EmojiSuggestions } from './EmojiSuggestions';
import {
  websocketServiceAtom,
  chatInputDraftAtom,
  chatAuthenticatedAtom,
  clientConfigStateAtom,
} from '../../stores/ClientConfigStore';
import { MessageType } from '../../../interfaces/socket-events';
import { Icon } from '../../ui/Icon/Icon';
import { Localization } from '../../../types/localization';
import { SignInLink } from '../SignInLink';
import styles from './ChatTextField.module.scss';

// Lazy loaded components

const EmojiPicker = dynamic(() => import('./EmojiPicker').then(mod => mod.EmojiPicker), {
  ssr: false,
  loading: PickerLoading,
});

const copy = Localization.Frontend.Chat;

export type ChatTextFieldProps = {
  defaultText?: string;
  enabled: boolean;
  focusInput: boolean;
  disabledPlaceholder?: string;
  characterLimit?: number;
  // Off while the connection is gone. The text can wait in the field.
  isConnected?: boolean;
  // Somebody has to wait before the next message, but can write it already.
  onHold?: boolean;
  // Somebody tried to send meanwhile.
  onHeld?: () => void;
  // A message that the server did not accept. It goes back into the field.
  returned?: { html: string };
  // Gets what was in the field when a message was sent.
  onSend?: (html: string) => void;
  // Somebody changed the text. Not called for what happens by itself.
  onEdit?: () => void;
};

const DEFAULT_CHARACTER_LIMIT = 300;
const maxNodeDepth = 10;
const maxSuggestions = 6;
const graphemer = new Graphemer();

const getNodeTextContent = (node, depth) => {
  let text = '';

  if (depth > maxNodeDepth) return text;
  if (node === null) return text;

  switch (node.nodeType) {
    case Node.CDATA_SECTION_NODE: // unlikely
    case Node.TEXT_NODE: {
      text = node.nodeValue;
      break;
    }
    case Node.ELEMENT_NODE: {
      switch (node.tagName.toLowerCase()) {
        case 'img': {
          text = node.getAttribute('alt') || '';
          break;
        }
        case 'br': {
          text = '\n';
          break;
        }
        case 'strong':
        case 'b': {
          /* markdown representation of bold/strong */
          text = '**';
          for (let i = 0; i < node.childNodes.length; i += 1) {
            text += getNodeTextContent(node.childNodes[i], depth + 1);
          }
          text += '**';
          break;
        }
        case 'em':
        case 'i': {
          /* markdown representation of italic/emphasis */
          text = '*';
          for (let i = 0; i < node.childNodes.length; i += 1) {
            text += getNodeTextContent(node.childNodes[i], depth + 1);
          }
          text += '*';
          break;
        }
        case 'p': {
          text = '\n';
          for (let i = 0; i < node.childNodes.length; i += 1) {
            text += getNodeTextContent(node.childNodes[i], depth + 1);
          }
          break;
        }
        case 'a':
        case 'span':
        case 'div': {
          for (let i = 0; i < node.childNodes.length; i += 1) {
            text += getNodeTextContent(node.childNodes[i], depth + 1);
          }
          break;
        }
        /* nodes which should specifically not be parsed */
        case 'script':
        case 'style': {
          break;
        }
        default: {
          text = node.textContent;
          break;
        }
      }
      break;
    }
    default:
      break;
  }
  return text;
};

const getTextContent = node => {
  const text = getNodeTextContent(node, 0)
    .replace(/^\s+/, '') /* remove leading whitespace */
    .replace(/\s+$/, '') /* remove trailing whitespace */
    .replace(/\n([^\n])/g, '  \n$1'); /* single line break to markdown break */
  return text;
};

type EmojiQuery = { node: Text; start: number; end: number; text: string };

// The ":name" being typed at the caret, if there is one.
const findEmojiQuery = (editor: HTMLElement): EmojiQuery | null => {
  const selection = window.getSelection();
  const node = selection?.anchorNode;
  if (!selection?.isCollapsed || node?.nodeType !== Node.TEXT_NODE || !editor.contains(node)) {
    return null;
  }
  const end = selection.anchorOffset;
  const match = node.nodeValue.slice(0, end).match(/(?:^|\s):([\w+-]{2,})$/);
  if (!match) return null;
  const text = match[1].toLowerCase();
  return { node: node as Text, start: end - text.length - 1, end, text };
};

const createEmojiImage = (name: string, src: string) => {
  const image = document.createElement('img');
  image.src = src;
  image.alt = `:${name}:`;
  image.title = `:${name}:`;
  image.className = 'emoji';
  return image;
};

const TextField: FC<ChatTextFieldProps> = ({
  defaultText,
  enabled,
  focusInput,
  disabledPlaceholder,
  characterLimit = DEFAULT_CHARACTER_LIMIT,
  isConnected = true,
  onHold = false,
  onHeld,
  returned,
  onSend,
  onEdit,
}) => {
  const { t } = useTranslation();
  const [inputDraft, setInputDraft] = useAtom(chatInputDraftAtom);
  const [characterCount, setCharacterCount] = useState(defaultText?.length ?? 0);
  const websocketService = useAtomValue(websocketServiceAtom);
  const authenticated = useAtomValue(chatAuthenticatedAtom);
  const { chatRequireAuthentication } = useAtomValue(clientConfigStateAtom);
  const [contentEditable, setContentEditable] = useState<HTMLElement>(null);
  const [customEmoji, setCustomEmoji] = useState<CustomEmoji[]>([]);
  const [suggestions, setSuggestions] = useState<CustomEmoji[]>([]);
  const [activeSuggestion, setActiveSuggestion] = useState(0);
  const [showPicker, setShowPicker] = useState(false);
  // The picker is heavy, so it mounts on first use and then stays.
  const [pickerMounted, setPickerMounted] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  // Where the caret was when focus moved to the picker.
  const caret = useRef<Range>(null);
  const dismissedQuery = useRef<string>(null);
  const preloaded = useRef(false);
  const suggestionsId = useId();

  const ready = isConnected && !onHold && characterCount > 0 && characterCount <= characterLimit;
  const suggesting = suggestions.length > 0;

  const onRootRef = el => {
    setContentEditable(el);
  };

  const getCharacterCount = () => {
    const message = getTextContent(contentEditable);
    return graphemer.countGraphemes(message);
  };

  const focusEditor = () => {
    contentEditable?.focus({ preventScroll: true });
    if (caret.current && contentEditable?.contains(caret.current.startContainer)) {
      const selection = window.getSelection();
      selection.removeAllRanges();
      selection.addRange(caret.current);
    }
  };

  const sendMessage = () => {
    // Sending on a closed socket loses the message, so the text stays put and
    // the connection notice above says what is going on.
    if (!websocketService?.isConnected()) {
      return;
    }
    if (onHold) {
      onHeld?.();
      return;
    }

    const message = getTextContent(contentEditable);
    const count = graphemer.countGraphemes(message);
    if (count === 0 || count > characterLimit) return;

    websocketService.send({ type: MessageType.CHAT, body: message });
    onSend?.(contentEditable.innerHTML);
    contentEditable.innerHTML = '';
    setInputDraft('');
    setSuggestions([]);
    setShowPicker(false);
  };

  const insertAtCaret = (node: Node) => {
    const range = caret.current;
    if (range && contentEditable.contains(range.startContainer)) {
      range.deleteContents();
      range.insertNode(node);
      range.setStartAfter(node);
      range.collapse(true);
    } else {
      contentEditable.appendChild(node);
      const end = document.createRange();
      end.selectNodeContents(contentEditable);
      end.collapse(false);
      caret.current = end;
    }
  };

  const onEmojiSelect = useCallback(
    emoji => {
      insertAtCaret(
        emoji.native
          ? document.createTextNode(emoji.native)
          : createEmojiImage(emoji.name, emoji.src),
      );
      onEdit?.();
    },
    [contentEditable, onEdit],
  );

  const updateSuggestions = () => {
    const query = contentEditable && findEmojiQuery(contentEditable);
    if (!query || query.text === dismissedQuery.current) {
      setSuggestions([]);
      if (!query) dismissedQuery.current = null;
      return;
    }
    dismissedQuery.current = null;
    const matches = customEmoji.filter(({ name }) => name.toLowerCase().includes(query.text));
    matches.sort(
      (a, b) =>
        Number(b.name.toLowerCase().startsWith(query.text)) -
        Number(a.name.toLowerCase().startsWith(query.text)),
    );
    setSuggestions(matches.slice(0, maxSuggestions));
    setActiveSuggestion(0);
  };

  const acceptSuggestion = (emoji: CustomEmoji) => {
    const query = findEmojiQuery(contentEditable);
    setSuggestions([]);
    if (!query) return;
    const range = document.createRange();
    range.setStart(query.node, query.start);
    range.setEnd(query.node, query.end);
    caret.current = range;
    insertAtCaret(createEmojiImage(emoji.name, emoji.url));
    // A no-break space: a plain one collapses at the end of the field.
    insertAtCaret(document.createTextNode('\u00a0'));
    focusEditor();
  };

  const onKeyDown = (e: React.KeyboardEvent) => {
    // Enter confirms a word while an input method is composing.
    if (e.nativeEvent.isComposing || e.keyCode === 229) return;

    if (suggesting) {
      const step = { ArrowDown: 1, ArrowUp: -1 }[e.key];
      if (step) {
        e.preventDefault();
        setActiveSuggestion(current => (current + step + suggestions.length) % suggestions.length);
        return;
      }
      if (e.key === 'Tab' || (e.key === 'Enter' && !e.shiftKey)) {
        e.preventDefault();
        acceptSuggestion(suggestions[activeSuggestion]);
        return;
      }
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        dismissedQuery.current = findEmojiQuery(contentEditable)?.text ?? null;
        setSuggestions([]);
        return;
      }
    }

    if (e.key === 'Enter' && !(e.shiftKey || e.metaKey || e.ctrlKey || e.altKey)) {
      e.preventDefault();
      sendMessage();
    }
  };

  const onPaste = evt => {
    evt.preventDefault();

    const clip = evt.clipboardData;
    const { types } = clip;
    const contentTypes = ['text/html', 'text/plain'];

    let content;

    for (let i = 0; i < contentTypes.length; i += 1) {
      const contentType = contentTypes[i];

      if (types.includes(contentType)) {
        content = clip.getData(contentType);
        break;
      }
    }

    if (!content) return;

    const sanitized = sanitizeHtml(content, {
      allowedTags: ['b', 'i', 'em', 'strong', 'a', 'br', 'p', 'img'],
      allowedAttributes: {
        img: ['class', 'alt', 'title', 'src'],
      },
      allowedClasses: {
        img: ['emoji'],
      },
      transformTags: {
        h1: 'p',
        h2: 'p',
        h3: 'p',
      },
    });

    // MDN lists this as deprecated, but it's the only way to save this paste
    // into the browser's Undo buffer. Plus it handles all the selection
    // deletion, caret positioning, etc automaticaly.
    if (sanitized) document.execCommand('insertHTML', false, sanitized);
  };

  const handleChange = () => {
    const count = getCharacterCount();
    setCharacterCount(count);

    if (count === 0 && contentEditable.children.length === 1) {
      /* if we have a single <br> element added by the browser, remove. */
      if (contentEditable.children[0].tagName.toLowerCase() === 'br') {
        contentEditable.removeChild(contentEditable.children[0]);
      }
    }

    updateSuggestions();

    // Persist draft to the shared draft atom so it survives mobile/desktop mode switches
    setInputDraft(contentEditable.innerHTML);
  };

  const putIntoField = (html: string) => {
    contentEditable.innerHTML = html;
    setInputDraft(html);
    setCharacterCount(getCharacterCount());
    if (document.activeElement === contentEditable) {
      window.getSelection().selectAllChildren(contentEditable);
      window.getSelection().collapseToEnd();
    }
  };

  // Focus the input when someone opens the chat. On a page load nobody has asked
  // for it yet, and it would take the page's shortcuts and skip links.
  useEffect(() => {
    if (!focusInput || !navigator.userActivation?.hasBeenActive) {
      return;
    }
    document.getElementById('chat-input-content-editable')?.focus({ preventScroll: true });
  }, []);

  // Restore draft from the shared draft atom when component mounts (e.g., after mobile/desktop switch)
  useEffect(() => {
    if (contentEditable && inputDraft) putIntoField(inputDraft);
  }, [contentEditable]);

  // The next message may have been started already.
  useEffect(() => {
    if (!contentEditable || !returned) return;
    const next = contentEditable.innerHTML;
    putIntoField(next ? `${returned.html}&nbsp;${next}` : returned.html);
  }, [returned]);

  useEffect(() => {
    if (!contentEditable) return undefined;
    const rememberCaret = () => {
      const selection = window.getSelection();
      if (selection?.rangeCount && contentEditable.contains(selection.anchorNode)) {
        caret.current = selection.getRangeAt(0).cloneRange();
      }
    };
    document.addEventListener('selectionchange', rememberCaret);
    return () => document.removeEventListener('selectionchange', rememberCaret);
  }, [contentEditable]);

  const closePicker = useCallback(() => setShowPicker(false), []);

  useEffect(() => {
    if (!showPicker) return undefined;
    const onPointerDown = (event: PointerEvent) => {
      const target = event.target as HTMLElement;
      if (!rootRef.current?.contains(target)) closePicker();
    };
    document.addEventListener('pointerdown', onPointerDown);
    return () => document.removeEventListener('pointerdown', onPointerDown);
  }, [showPicker]);

  // There can be hundreds of custom emoji, so they only load once someone
  // reaches for the picker.
  const preloadCustomEmoji = () => {
    if (preloaded.current) return;
    preloaded.current = true;
    customEmoji.forEach(({ url }) => {
      const link = document.createElement('link');
      link.href = url;
      link.rel = 'preload';
      link.as = 'image';
      document.head.appendChild(link);
    });
  };

  const togglePicker = () => {
    preloadCustomEmoji();
    setPickerMounted(true);
    setSuggestions([]);
    setShowPicker(!showPicker);
  };

  const onPickerKeyDown = (event: React.KeyboardEvent) => {
    if (event.key !== 'Escape') return;
    event.stopPropagation();
    closePicker();
    focusEditor();
  };

  const getCustomEmoji = async () => {
    try {
      const response = await fetch(`/api/emoji`);
      setCustomEmoji(await response.json());
    } catch (e) {
      console.error('cannot fetch custom emoji', e);
    }
  };

  useEffect(() => {
    getCustomEmoji();
  }, []);

  const offersAuthentication = !enabled && chatRequireAuthentication && !authenticated;

  return (
    <div id="chat-input" className={styles.root} ref={rootRef}>
      {suggesting && (
        <EmojiSuggestions
          id={suggestionsId}
          emoji={suggestions}
          active={activeSuggestion}
          onHover={setActiveSuggestion}
          onSelect={acceptSuggestion}
        />
      )}
      {enabled && pickerMounted && (
        // eslint-disable-next-line jsx-a11y/no-noninteractive-element-interactions
        <div
          className={styles.picker}
          role="dialog"
          aria-label={t(copy.emojiPickerLabel)}
          data-open={showPicker || undefined}
          // Capturing, because the picker keeps Escape to itself.
          onKeyDownCapture={onPickerKeyDown}
        >
          <EmojiPicker customEmoji={customEmoji} onEmojiSelect={onEmojiSelect} open={showPicker} />
        </div>
      )}
      <div
        className={classNames(styles.field, {
          [styles.maxCharacters]: characterCount > characterLimit,
          [styles.disabled]: !enabled,
        })}
      >
        {!enabled && (
          <span className={styles.lock}>
            <Icon icon={SquareLock02Icon} size={16} />
          </span>
        )}
        <ContentEditable
          id="chat-input-content-editable"
          html={defaultText || ''}
          placeholder={
            enabled
              ? t(copy.placeholder)
              : disabledPlaceholder || t(Localization.Frontend.chatDisabled)
          }
          disabled={!enabled}
          onKeyDown={onKeyDown}
          onKeyUp={event =>
            event.key.match(/^(Arrow(Left|Right)|Home|End)$/) && updateSuggestions()
          }
          onBlur={() => setSuggestions([])}
          onContentChange={handleChange}
          onInput={onEdit}
          onPaste={onPaste}
          onRootRef={onRootRef}
          className={styles.editor}
          role="textbox"
          aria-label={t(copy.inputLabel)}
          aria-multiline="true"
          aria-disabled={!enabled}
          aria-autocomplete="list"
          aria-controls={suggesting ? suggestionsId : undefined}
          aria-activedescendant={suggesting ? `${suggestionsId}-${activeSuggestion}` : undefined}
          enterKeyHint="send"
        />
        {enabled && (
          <div className={styles.actions}>
            <CharacterMeter count={characterCount} limit={characterLimit} />
            <button
              type="button"
              aria-label={t(copy.emojiButton)}
              aria-expanded={showPicker}
              aria-haspopup="dialog"
              id="djl-stream-emoji-picker-button"
              className={styles.emojiButton}
              title={t(copy.emojiButton)}
              onPointerEnter={preloadCustomEmoji}
              onClick={togglePicker}
              onKeyDown={showPicker ? onPickerKeyDown : undefined}
            >
              <Icon icon={SmileIcon} size={20} />
            </button>
            {/* Keeping the press from taking focus holds the phone keyboard open between messages. */}
            <button
              type="button"
              aria-label={t(copy.sendButton)}
              aria-disabled={!ready}
              id="djl-stream-send-message-button"
              className={styles.sendButton}
              data-ready={ready || undefined}
              title={t(copy.sendButton)}
              onMouseDown={event => event.preventDefault()}
              onClick={sendMessage}
            >
              <span className={styles.sendIdle}>
                <Icon icon={Sent02Icon} size={18} />
              </span>
              <span className={styles.sendReady}>
                <Icon icon={ArrowUp02Icon} size={18} />
              </span>
            </button>
          </div>
        )}
        {offersAuthentication && (
          <SignInLink className={styles.signIn}>{t(copy.authenticateAction)}</SignInLink>
        )}
      </div>
    </div>
  );
};

// Not drawn again for each message that others write.
export const ChatTextField = memo(TextField);
