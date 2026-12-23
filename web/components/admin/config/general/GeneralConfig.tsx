import EditInstanceDetails from './EditInstanceDetails';
import EditInstanceTags from './EditInstanceTags';
import EditSocialLinks from './EditSocialLinks';
import EditPageContent from './EditPageContent';

// eslint-disable-next-line react/function-component-definition
export default function PublicFacingDetails() {
  return (
    <>
      <EditInstanceDetails />
      <EditInstanceTags />
      <EditSocialLinks />
      <EditPageContent />
    </>
  );
}
