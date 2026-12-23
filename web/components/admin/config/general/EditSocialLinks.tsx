import { useState, useContext, useEffect } from 'react';
import { Button, Input, Modal } from 'antd';
import { motion, useReducedMotion } from 'motion/react';
import {
  ArrowDown01Icon,
  ArrowUp01Icon,
  Delete02Icon,
  Link04Icon,
  PlusSignIcon,
} from '@hugeicons/core-free-icons';
import { useTranslation } from '../../../../utils/useTranslation';
import { Icon } from '../../../ui/Icon/Icon';
import { SocialDropdown } from '../../SocialDropdown';
import { fetchData, SOCIAL_PLATFORMS_LIST } from '../../../../utils/apis';
import { ServerStatusContext } from '../../../../utils/server-status-context';
import {
  API_SOCIAL_HANDLES,
  postConfigUpdateToAPI,
  DEFAULT_SOCIAL_HANDLE,
  OTHER_SOCIAL_HANDLE_OPTION,
} from '../../../../utils/config-constants';
import { UpdateArgs } from '../../../../types/config-section';
import {
  isValidAccount,
  isValidUrl,
  DEFAULT_TEXTFIELD_URL_PATTERN,
} from '../../../../utils/validators';
import { TextField } from '../../TextField';
import { STATUS_ERROR, STATUS_PROCESSING, STATUS_SUCCESS } from '../../../../utils/input-statuses';
import { useSubmitStatus } from '../../../../utils/useSubmitStatus';
import { Localization } from '../../../../types/localization';
import { FormStatusIndicator } from '../../FormStatusIndicator';
import { EmptyState, Panel } from '../../ui/AdminPage';
import { Field } from '../../ui/Field';
import styles from './EditSocialLinks.module.scss';

// eslint-disable-next-line react/function-component-definition
export default function EditSocialLinks() {
  const [availableIconsList, setAvailableIconsList] = useState([]);
  const [currentSocialHandles, setCurrentSocialHandles] = useState([]);

  const [displayModal, setDisplayModal] = useState(false);
  const [displayOther, setDisplayOther] = useState(false);
  const [modalProcessing, setModalProcessing] = useState(false);
  const [editId, setEditId] = useState(-1);

  // current data inside modal
  const [modalDataState, setModalDataState] = useState(DEFAULT_SOCIAL_HANDLE);

  const { t } = useTranslation();
  const reduceMotion = useReducedMotion();
  const [submitStatus, setSubmitStatus] = useSubmitStatus();

  const serverStatusData = useContext(ServerStatusContext);
  const { serverConfig, setFieldInConfigState } = serverStatusData || {};

  const { instanceDetails } = serverConfig;
  const { socialHandles: initialSocialHandles } = instanceDetails;

  const PLACEHOLDERS = {
    mastodon: 'https://mastodon.social/@username',
    twitter: 'https://twitter.com/username',
  };

  const getAvailableIcons = async () => {
    try {
      const result = await fetchData(SOCIAL_PLATFORMS_LIST, { auth: false });
      const list = Object.keys(result).map(item => ({
        key: item,
        ...result[item],
      }));
      setAvailableIconsList(list);
    } catch (error) {
      console.log(error);
      //  do nothing
    }
  };

  const isPredefinedSocial = (platform: string) =>
    availableIconsList.find(item => item.key === platform) || false;

  const selectedOther =
    displayOther ||
    (modalDataState.platform !== '' &&
      !availableIconsList.find(item => item.key === modalDataState.platform));

  useEffect(() => {
    getAvailableIcons();
  }, []);

  useEffect(() => {
    if (instanceDetails.socialHandles) {
      setCurrentSocialHandles(initialSocialHandles);
    }
  }, [instanceDetails]);

  const resetModal = () => {
    setDisplayModal(false);
    setEditId(-1);
    setDisplayOther(false);
    setModalProcessing(false);
    setModalDataState({ ...DEFAULT_SOCIAL_HANDLE });
  };

  const handleModalCancel = () => {
    resetModal();
  };

  const updateModalState = (fieldName: string, value: string) => {
    setModalDataState({
      ...modalDataState,
      [fieldName]: value,
    });
  };
  const handleDropdownSelect = (value: string) => {
    if (value === OTHER_SOCIAL_HANDLE_OPTION) {
      setDisplayOther(true);
      updateModalState('platform', '');
    } else {
      setDisplayOther(false);
      updateModalState('platform', value);
    }
  };
  const handleOtherNameChange = event => {
    const { value } = event.target;
    updateModalState('platform', value);
  };

  const handleUrlChange = ({ value }: UpdateArgs) => {
    updateModalState('url', value);
  };

  // posts all the variants at once as an array obj
  const postUpdateToAPI = async (postValue: any) => {
    if (!displayModal) {
      // only create the processing status if the modal is inactive
      setSubmitStatus(STATUS_PROCESSING);
    }
    await postConfigUpdateToAPI({
      apiPath: API_SOCIAL_HANDLES,
      data: { value: postValue },
      onSuccess: () => {
        setFieldInConfigState({
          fieldName: 'socialHandles',
          value: postValue,
          path: 'instanceDetails',
        });

        // close modal
        setModalProcessing(false);
        handleModalCancel();

        setSubmitStatus(STATUS_SUCCESS);
      },
      onError: (message: string) => {
        setSubmitStatus(
          STATUS_ERROR,
          t(Localization.Admin.StatusMessages.thereWasAnError, { message }),
        );
        setModalProcessing(false);
      },
    });
  };

  // on Ok, send all of dataState to api
  // show loading
  // close modal when api is done
  const handleModalOk = () => {
    setModalProcessing(true);
    const postData = currentSocialHandles.length ? [...currentSocialHandles] : [];
    if (editId === -1) {
      postData.push(modalDataState);
    } else {
      postData.splice(editId, 1, modalDataState);
    }
    postUpdateToAPI(postData);
  };

  const handleDeleteItem = (index: number) => {
    const postData = [...currentSocialHandles];
    postData.splice(index, 1);
    postUpdateToAPI(postData);
  };

  const handleMoveItemUp = (index: number) => {
    if (index <= 0 || index >= currentSocialHandles.length) {
      return;
    }
    const postData = [...currentSocialHandles];
    const tmp = postData[index - 1];
    postData[index - 1] = postData[index];
    postData[index] = tmp;
    postUpdateToAPI(postData);
  };

  const handleMoveItemDown = (index: number) => {
    if (index < 0 || index >= currentSocialHandles.length - 1) {
      return;
    }
    const postData = [...currentSocialHandles];
    const tmp = postData[index + 1];
    postData[index + 1] = postData[index];
    postData[index] = tmp;
    postUpdateToAPI(postData);
  };

  const handleEditItem = (index: number) => {
    const platformInfo = currentSocialHandles[index];
    setEditId(index);
    setModalDataState({ ...platformInfo });
    setDisplayModal(true);
    if (!isPredefinedSocial(platformInfo.platform)) {
      setDisplayOther(true);
    }
  };

  const isValid = (url: string, platform: string) => {
    if (platform === '') {
      return false;
    }
    if (platform === 'xmpp') {
      return isValidAccount(url, 'xmpp');
    }

    return isValidUrl(url);
  };

  const okButtonProps = {
    disabled: !isValid(modalDataState.url, modalDataState.platform),
  };

  const addButton = (
    <Button
      size="small"
      icon={<Icon icon={PlusSignIcon} size={16} />}
      onClick={() => {
        resetModal();
        setDisplayModal(true);
      }}
    >
      {t(Localization.Admin.SocialLinks.add)}
    </Button>
  );

  return (
    <Panel
      title={t(Localization.Admin.SocialLinks.title)}
      description={t(Localization.Admin.SocialLinks.description)}
      actions={
        <>
          {!displayModal && <FormStatusIndicator status={submitStatus} />}
          {currentSocialHandles.length > 0 && addButton}
        </>
      }
    >
      {currentSocialHandles.length === 0 ? (
        <EmptyState
          icon={<Icon icon={Link04Icon} size={22} />}
          title={t(Localization.Admin.SocialLinks.emptyTitle)}
          action={addButton}
        >
          {t(Localization.Admin.SocialLinks.emptyText)}
        </EmptyState>
      ) : (
        <ul className={styles.list}>
          {currentSocialHandles.map(({ platform, url }, index) => {
            const known = isPredefinedSocial(platform);
            const label = known ? known.platform : platform;
            return (
              <motion.li
                key={`${platform}-${url}`}
                layout={reduceMotion ? false : 'position'}
                transition={{ duration: 0.24, ease: [0.22, 1, 0.36, 1] }}
                className={styles.item}
              >
                <span className={styles.icon}>
                  {known ? <img src={known.icon} alt="" /> : <Icon icon={Link04Icon} size={16} />}
                </span>
                <span className={styles.text}>
                  <strong>{label}</strong>
                  <span title={url}>{url}</span>
                </span>
                <span className={styles.actions}>
                  <Button
                    type="text"
                    size="small"
                    disabled={index === 0}
                    icon={<Icon icon={ArrowUp01Icon} size={16} />}
                    aria-label={t(Localization.Admin.SocialLinks.moveUp, { name: label })}
                    onClick={() => handleMoveItemUp(index)}
                  />
                  <Button
                    type="text"
                    size="small"
                    disabled={index === currentSocialHandles.length - 1}
                    icon={<Icon icon={ArrowDown01Icon} size={16} />}
                    aria-label={t(Localization.Admin.SocialLinks.moveDown, { name: label })}
                    onClick={() => handleMoveItemDown(index)}
                  />
                  <Button type="text" size="small" onClick={() => handleEditItem(index)}>
                    {t(Localization.Admin.SocialLinks.edit)}
                  </Button>
                  <Button
                    type="text"
                    size="small"
                    danger
                    icon={<Icon icon={Delete02Icon} size={16} />}
                    aria-label={t(Localization.Admin.Form.remove, { name: label })}
                    onClick={() => handleDeleteItem(index)}
                  />
                </span>
              </motion.li>
            );
          })}
        </ul>
      )}

      <Modal
        title={t(
          editId === -1
            ? Localization.Admin.SocialLinks.addTitle
            : Localization.Admin.SocialLinks.editTitle,
        )}
        width={480}
        open={displayModal}
        onOk={handleModalOk}
        okText={t(Localization.Admin.Form.save)}
        cancelText={t(Localization.Admin.SocialLinks.cancel)}
        onCancel={handleModalCancel}
        confirmLoading={modalProcessing}
        okButtonProps={okButtonProps}
      >
        <SocialDropdown
          iconList={availableIconsList}
          selectedOption={selectedOther ? OTHER_SOCIAL_HANDLE_OPTION : modalDataState.platform}
          onSelected={handleDropdownSelect}
        />
        {displayOther && (
          <Field
            label={t(Localization.Admin.SocialLinks.otherName)}
            htmlFor="social-other-name"
            stacked
          >
            <Input
              id="social-other-name"
              value={modalDataState.platform}
              onChange={handleOtherNameChange}
            />
          </Field>
        )}
        <TextField
          fieldName="social-url"
          label={t(Localization.Admin.SocialLinks.url)}
          placeholder={
            PLACEHOLDERS[modalDataState.platform] ||
            t(Localization.Admin.SocialLinks.urlPlaceholder)
          }
          value={modalDataState.url}
          onChange={handleUrlChange}
          useTrim
          type="url"
          pattern={DEFAULT_TEXTFIELD_URL_PATTERN}
          status={submitStatus?.type === STATUS_ERROR ? submitStatus : null}
        />
      </Modal>
    </Panel>
  );
}
